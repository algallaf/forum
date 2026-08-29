package db

import (
	"database/sql"
	"fmt"
	"strings"

	"forum/models"
)

// InitDB creates all tables the app needs if they don't already exist.
// Previously this only called conn.Ping(), which never created any schema —
// every query would fail with "no such table" on a fresh database.
func InitDB(conn *sql.DB) error {
	if err := conn.Ping(); err != nil {
		return err
	}

	stmts := []string{
		`CREATE TABLE IF NOT EXISTS users (
			user_id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT UNIQUE NOT NULL,
			username TEXT NOT NULL,
			password_hash TEXT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS categories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE
		)`,
		`CREATE TABLE IF NOT EXISTS posts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			title TEXT NOT NULL,
			body TEXT NOT NULL,
			category_id INTEGER NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS post_categories (
			post_id INTEGER NOT NULL,
			category_id INTEGER NOT NULL,
			PRIMARY KEY (post_id, category_id),
			FOREIGN KEY (post_id) REFERENCES posts(id),
			FOREIGN KEY (category_id) REFERENCES categories(id)
		)`,
		`CREATE TABLE IF NOT EXISTS comments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			post_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			body TEXT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS post_reactions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			post_id INTEGER NOT NULL,
			reaction_type TEXT NOT NULL CHECK(reaction_type IN ('like', 'dislike')),
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(user_id, post_id)
		)`,
		`CREATE TABLE IF NOT EXISTS comment_reactions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			comment_id INTEGER NOT NULL,
			reaction_type TEXT NOT NULL CHECK(reaction_type IN ('like', 'dislike')),
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(user_id, comment_id)
		)`,
		`INSERT OR IGNORE INTO categories (id, name) VALUES
		    (1, 'General'),
		    (2, 'Technology'),
		    (3, 'Gaming'),
		    (4, 'Movies'),
		    (5, 'Music'),
		    (6, 'Travel'),
		    (7, 'Food')`,
		// Keep category assignments from databases created before posts supported
		// more than one category.
		`INSERT OR IGNORE INTO post_categories (post_id, category_id)
		 SELECT id, category_id FROM posts WHERE category_id IS NOT NULL`,
	}

	for _, stmt := range stmts {
		if _, err := conn.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

// CreatePost creates a post and assigns every supplied category to it.
func CreatePost(conn *sql.DB, userID int, title, body string, categoryIDs []int) (int, error) {
	if len(categoryIDs) == 0 {
		return 0, fmt.Errorf("at least one category is required")
	}
// do all of them or non of them
	tx, err := conn.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
// did u write the same category ?
	seen := make(map[int]struct{}, len(categoryIDs))
	uniqueIDs := make([]int, 0, len(categoryIDs))

	for _, categoryID := range categoryIDs {
		if categoryID <= 0 {
			return 0, fmt.Errorf("invalid category")
		}
		if _, exists := seen[categoryID]; exists {
			continue
		}
		var exists int
		if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM categories WHERE id = ?)`, categoryID).Scan(&exists); err != nil {
			return 0, err
		}
		if exists == 0 {
			return 0, fmt.Errorf("invalid category")
		}
		seen[categoryID] = struct{}{}
		uniqueIDs = append(uniqueIDs, categoryID)
	}

	// category_id remains populated for compatibility with existing databases.
	res, err := tx.Exec(`INSERT INTO posts (user_id, title, body, category_id) VALUES (?, ?, ?, ?)`, userID, title, body, uniqueIDs[0])
	if err != nil {
		return 0, err
	}
	postID, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	for _, categoryID := range uniqueIDs {
		if _, err := tx.Exec(`INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)`, postID, categoryID); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return int(postID), nil
}

func ListPosts(conn *sql.DB) ([]models.Post, error) {
	if conn == nil {
		return nil, nil
	}
	return queryPosts(conn, `
SELECT
  p.id,
  p.user_id,
  p.title,
  p.body,
  p.category_id,
  COALESCE(c.name, '') AS category_name,
  u.username,
  p.created_at,
  COALESCE((SELECT COUNT(*) FROM post_reactions pr WHERE pr.post_id = p.id AND pr.reaction_type = 'like'), 0) AS likes,
  COALESCE((SELECT COUNT(*) FROM post_reactions pr WHERE pr.post_id = p.id AND pr.reaction_type = 'dislike'), 0) AS dislikes
FROM posts p
JOIN users u ON u.user_id = p.user_id
LEFT JOIN categories c ON c.id = p.category_id
ORDER BY p.created_at DESC`)
}

// PostsByCategory returns every post tagged with ALL of the given category
// IDs (an "AND" match: selecting Movies + Technology only shows posts that
// have both). Passing no IDs returns every post.
func PostsByCategory(conn *sql.DB, catIDs []int) ([]models.Post, error) {
	if len(catIDs) == 0 {
		return ListPosts(conn)
	}

	placeholders := make([]string, len(catIDs))
	args := make([]interface{}, len(catIDs))
	for i, id := range catIDs {
		placeholders[i] = "?"
		args[i] = id
	}
	// HAVING COUNT(...) = N needs the count of selected categories too.
	args = append(args, len(catIDs))

	query := fmt.Sprintf(`
SELECT
  p.id, p.user_id, p.title, p.body, p.category_id,
  COALESCE(c.name, '') AS category_name, u.username, p.created_at,
  COALESCE((SELECT COUNT(*) FROM post_reactions pr WHERE pr.post_id = p.id AND pr.reaction_type = 'like'), 0) AS likes,
  COALESCE((SELECT COUNT(*) FROM post_reactions pr WHERE pr.post_id = p.id AND pr.reaction_type = 'dislike'), 0) AS dislikes
FROM posts p
JOIN users u ON u.user_id = p.user_id
LEFT JOIN categories c ON c.id = p.category_id
WHERE p.id IN (
  SELECT pc.post_id
  FROM post_categories pc
  WHERE pc.category_id IN (%s)
  GROUP BY pc.post_id
  HAVING COUNT(DISTINCT pc.category_id) = ?
)
ORDER BY p.created_at DESC`, strings.Join(placeholders, ","))

	return queryPosts(conn, query, args...)
}

func PostsByUser(conn *sql.DB, userID int) ([]models.Post, error) {
	return queryPosts(conn, `
SELECT
  p.id,
  p.user_id,
  p.title,
  p.body,
  p.category_id,
  COALESCE(c.name, '') AS category_name,
  u.username,
  p.created_at,
  COALESCE((SELECT COUNT(*) FROM post_reactions pr WHERE pr.post_id = p.id AND pr.reaction_type = 'like'), 0) AS likes,
  COALESCE((SELECT COUNT(*) FROM post_reactions pr WHERE pr.post_id = p.id AND pr.reaction_type = 'dislike'), 0) AS dislikes
FROM posts p
JOIN users u ON u.user_id = p.user_id
LEFT JOIN categories c ON c.id = p.category_id
WHERE p.user_id = ?
ORDER BY p.created_at DESC`, userID)
}

func PostsLikedByUser(conn *sql.DB, userID int) ([]models.Post, error) {
	return queryPosts(conn, `
SELECT
  p.id,
  p.user_id,
  p.title,
  p.body,
  p.category_id,
  COALESCE(c.name, '') AS category_name,
  u.username,
  p.created_at,
  COALESCE((SELECT COUNT(*) FROM post_reactions pr WHERE pr.post_id = p.id AND pr.reaction_type = 'like'), 0) AS likes,
  COALESCE((SELECT COUNT(*) FROM post_reactions pr WHERE pr.post_id = p.id AND pr.reaction_type = 'dislike'), 0) AS dislikes
FROM posts p
JOIN users u ON u.user_id = p.user_id
JOIN post_reactions pr2 ON pr2.post_id = p.id AND pr2.user_id = ? AND pr2.reaction_type = 'like'
LEFT JOIN categories c ON c.id = p.category_id
ORDER BY p.created_at DESC`, userID)
}

func queryPosts(conn *sql.DB, query string, args ...any) ([]models.Post, error) {
	rows, err := conn.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var p models.Post
		if err := rows.Scan(&p.ID, &p.UserID, &p.Title, &p.Body, &p.CategoryID, &p.CategoryName, &p.Username, &p.CreatedAt, &p.Likes, &p.Dislikes); err != nil {
			return nil, err
		}
		categories, err := postCategories(conn, p.ID)
		if err != nil {
			return nil, err
		}
		p.Categories = categories
		posts = append(posts, p)
	}
	return posts, rows.Err()
}

func postCategories(conn *sql.DB, postID int) ([]models.Category, error) {
	rows, err := conn.Query(`
SELECT c.id, c.name
FROM categories c
JOIN post_categories pc ON pc.category_id = c.id
WHERE pc.post_id = ?
ORDER BY c.name`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var category models.Category
		if err := rows.Scan(&category.ID, &category.Name); err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}
	return categories, rows.Err()
}
