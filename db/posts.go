package db

import (
	"database/sql"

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
		`INSERT OR IGNORE INTO categories (id, name) VALUES (1, 'General')`,
	}

	for _, stmt := range stmts {
		if _, err := conn.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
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

func PostsByCategory(conn *sql.DB, catID int) ([]models.Post, error) {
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
WHERE p.category_id = ?
ORDER BY p.created_at DESC`, catID)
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
		posts = append(posts, p)
	}
	return posts, rows.Err()
}
