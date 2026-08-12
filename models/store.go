package models

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Category struct {
	ID   int
	Name string
}

type Post struct {
	ID           int
	UserID       int
	Title        string
	Body         string
	CategoryID   int
	CategoryName string
	Username     string
	CreatedAt    time.Time
	Likes        int
	Dislikes     int
	Categories   []Category
	MyReaction   int
}

type Comment struct {
	ID         int
	PostID     int
	UserID     int
	Body       string
	Username   string
	CreatedAt  time.Time
	Likes      int
	Dislikes   int
	MyReaction int
}

type PostView struct {
	ID         int
	Title      string
	Body       string
	Username   string
	CreatedAt  time.Time
	Categories []Category
	Likes      int
	Dislikes   int
	MyReaction int
}

type CommentView struct {
	ID         int
	Body       string
	Username   string
	CreatedAt  time.Time
	Likes      int
	Dislikes   int
	MyReaction int
}

func InitDB(db *sql.DB) error {
	schema := []string{
		`CREATE TABLE IF NOT EXISTS users (
            user_id INTEGER PRIMARY KEY AUTOINCREMENT,
            email TEXT NOT NULL UNIQUE,
            username TEXT NOT NULL UNIQUE,
            password_hash TEXT NOT NULL,
            created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
        );`,
		`CREATE TABLE IF NOT EXISTS categories (
            category_id INTEGER PRIMARY KEY AUTOINCREMENT,
            name TEXT NOT NULL UNIQUE
        );`,
		`CREATE TABLE IF NOT EXISTS posts (
            post_id INTEGER PRIMARY KEY AUTOINCREMENT,
            user_id INTEGER NOT NULL,
            title TEXT NOT NULL,
            body TEXT NOT NULL,
            created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
            FOREIGN KEY(user_id) REFERENCES users(user_id)
        );`,
		`CREATE TABLE IF NOT EXISTS comments (
            comment_id INTEGER PRIMARY KEY AUTOINCREMENT,
            post_id INTEGER NOT NULL,
            user_id INTEGER NOT NULL,
            body TEXT NOT NULL,
            created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
            FOREIGN KEY(post_id) REFERENCES posts(post_id),
            FOREIGN KEY(user_id) REFERENCES users(user_id)
        );`,
		`CREATE TABLE IF NOT EXISTS post_categories (
            post_id INTEGER NOT NULL,
            category_id INTEGER NOT NULL,
            PRIMARY KEY(post_id, category_id),
            FOREIGN KEY(post_id) REFERENCES posts(post_id),
            FOREIGN KEY(category_id) REFERENCES categories(category_id)
        );`,
		`CREATE TABLE IF NOT EXISTS post_reactions (
            user_id INTEGER NOT NULL,
            post_id INTEGER NOT NULL,
            reaction INTEGER NOT NULL CHECK (reaction IN (1, -1)),
            created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
            PRIMARY KEY(user_id, post_id),
            FOREIGN KEY(user_id) REFERENCES users(user_id),
            FOREIGN KEY(post_id) REFERENCES posts(post_id)
        );`,
		`CREATE TABLE IF NOT EXISTS comment_reactions (
            user_id INTEGER NOT NULL,
            comment_id INTEGER NOT NULL,
            reaction INTEGER NOT NULL CHECK (reaction IN (1, -1)),
            created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
            PRIMARY KEY(user_id, comment_id),
            FOREIGN KEY(user_id) REFERENCES users(user_id),
            FOREIGN KEY(comment_id) REFERENCES comments(comment_id)
        );`,
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	for _, q := range schema {
		if _, err := tx.Exec(q); err != nil {
			tx.Rollback()
			return err
		}
	}

	categories := []string{"General", "Announcements", "Programming", "Support"}
	for _, name := range categories {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO categories(name) VALUES(?)`, name); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func CreateUser(db *sql.DB, email, username, passwordHash string) (int, error) {
	res, err := db.Exec(`INSERT INTO users(email, username, password_hash) VALUES(?, ?, ?)`, email, username, passwordHash)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return 0, fmt.Errorf("email or username already taken")
		}
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

func GetUserByEmail(db *sql.DB, email string) (*User, error) {
	row := db.QueryRow(`SELECT user_id, email, username, password_hash, created_at FROM users WHERE email = ?`, email)
	var user User
	if err := row.Scan(&user.ID, &user.Email, &user.Username, &user.PasswordHash, &user.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func GetUserByUsername(db *sql.DB, username string) (*User, error) {
	row := db.QueryRow(`SELECT user_id, email, username, password_hash, created_at FROM users WHERE username = ?`, username)
	var user User
	if err := row.Scan(&user.ID, &user.Email, &user.Username, &user.PasswordHash, &user.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func GetCategories(db *sql.DB) ([]Category, error) {
	rows, err := db.Query(`SELECT category_id, name FROM categories ORDER BY category_id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, rows.Err()
}

func CreatePost(db *sql.DB, userID int, title, body string, categoryIDs []int) (int, error) {
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	res, err := tx.Exec(`INSERT INTO posts(user_id, title, body) VALUES(?, ?, ?)`, userID, title, body)
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	postID, err := res.LastInsertId()
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	for _, categoryID := range categoryIDs {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO post_categories(post_id, category_id) VALUES(?, ?)`, postID, categoryID); err != nil {
			tx.Rollback()
			return 0, err
		}
	}
	return int(postID), tx.Commit()
}

func CreateComment(db *sql.DB, userID, postID int, body string) error {
	if _, err := db.Exec(`INSERT INTO comments(post_id, user_id, body) VALUES(?, ?, ?)`, postID, userID, body); err != nil {
		return err
	}
	return nil
}

func GetPost(db *sql.DB, postID, currentUserID int) (*PostView, error) {
	query := `SELECT p.post_id, p.title, p.body, p.created_at, u.username,
        COALESCE(SUM(CASE WHEN pr.reaction = 1 THEN 1 ELSE 0 END), 0) AS likes,
        COALESCE(SUM(CASE WHEN pr.reaction = -1 THEN 1 ELSE 0 END), 0) AS dislikes,
        COALESCE((SELECT reaction FROM post_reactions WHERE post_id = p.post_id AND user_id = ?), 0) AS my_reaction
    FROM posts p
    JOIN users u ON u.user_id = p.user_id
    LEFT JOIN post_reactions pr ON pr.post_id = p.post_id
    WHERE p.post_id = ?
    GROUP BY p.post_id`

	row := db.QueryRow(query, currentUserID, postID)
	var post PostView
	if err := row.Scan(&post.ID, &post.Title, &post.Body, &post.CreatedAt, &post.Username, &post.Likes, &post.Dislikes, &post.MyReaction); err != nil {
		return nil, err
	}
	categories, err := GetPostCategories(db, postID)
	if err != nil {
		return nil, err
	}
	post.Categories = categories
	return &post, nil
}

func GetPostCategories(db *sql.DB, postID int) ([]Category, error) {
	rows, err := db.Query(`SELECT c.category_id, c.name
        FROM categories c
        JOIN post_categories pc ON pc.category_id = c.category_id
        WHERE pc.post_id = ?
        ORDER BY c.name`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, rows.Err()
}

func ListPosts(db *sql.DB, currentUserID, categoryID int, filter string) ([]PostView, error) {
	base := `SELECT p.post_id, p.title, p.body, p.created_at, u.username,
        COALESCE(SUM(CASE WHEN pr.reaction = 1 THEN 1 ELSE 0 END), 0) AS likes,
        COALESCE(SUM(CASE WHEN pr.reaction = -1 THEN 1 ELSE 0 END), 0) AS dislikes,
        COALESCE((SELECT reaction FROM post_reactions WHERE post_id = p.post_id AND user_id = ?), 0) AS my_reaction
    FROM posts p
    JOIN users u ON u.user_id = p.user_id
    LEFT JOIN post_reactions pr ON pr.post_id = p.post_id
    WHERE 1 = 1`

	var args []interface{}
	args = append(args, currentUserID)

	if categoryID > 0 {
		base += ` AND EXISTS (SELECT 1 FROM post_categories pc WHERE pc.post_id = p.post_id AND pc.category_id = ?)`
		args = append(args, categoryID)
	}
	if filter == "mine" && currentUserID > 0 {
		base += ` AND p.user_id = ?`
		args = append(args, currentUserID)
	}
	if filter == "liked" && currentUserID > 0 {
		base += ` AND EXISTS (SELECT 1 FROM post_reactions pr2 WHERE pr2.post_id = p.post_id AND pr2.user_id = ? AND pr2.reaction = 1)`
		args = append(args, currentUserID)
	}
	base += ` GROUP BY p.post_id ORDER BY p.created_at DESC`

	rows, err := db.Query(base, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []PostView
	for rows.Next() {
		var post PostView
		if err := rows.Scan(&post.ID, &post.Title, &post.Body, &post.CreatedAt, &post.Username, &post.Likes, &post.Dislikes, &post.MyReaction); err != nil {
			return nil, err
		}
		categories, err := GetPostCategories(db, post.ID)
		if err != nil {
			return nil, err
		}
		post.Categories = categories
		posts = append(posts, post)
	}
	return posts, rows.Err()
}

func GetCommentsForPost(db *sql.DB, postID, currentUserID int) ([]CommentView, error) {
	rows, err := db.Query(`SELECT c.comment_id, c.body, c.created_at, u.username,
        COALESCE(SUM(CASE WHEN cr.reaction = 1 THEN 1 ELSE 0 END), 0) AS likes,
        COALESCE(SUM(CASE WHEN cr.reaction = -1 THEN 1 ELSE 0 END), 0) AS dislikes,
        COALESCE((SELECT reaction FROM comment_reactions WHERE comment_id = c.comment_id AND user_id = ?), 0) AS my_reaction
    FROM comments c
    JOIN users u ON u.user_id = c.user_id
    LEFT JOIN comment_reactions cr ON cr.comment_id = c.comment_id
    WHERE c.post_id = ?
    GROUP BY c.comment_id
    ORDER BY c.created_at ASC`, currentUserID, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []CommentView
	for rows.Next() {
		var comment CommentView
		if err := rows.Scan(&comment.ID, &comment.Body, &comment.CreatedAt, &comment.Username, &comment.Likes, &comment.Dislikes, &comment.MyReaction); err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}
	return comments, rows.Err()
}

func VotePost(db *sql.DB, userID, postID, reaction int) error {
	if reaction != 1 && reaction != -1 {
		return errors.New("invalid reaction")
	}
	_, err := db.Exec(`INSERT INTO post_reactions(user_id, post_id, reaction) VALUES(?, ?, ?)
        ON CONFLICT(user_id, post_id) DO UPDATE SET reaction = excluded.reaction, created_at = CURRENT_TIMESTAMP`, userID, postID, reaction)
	return err
}

func VoteComment(db *sql.DB, userID, commentID, reaction int) error {
	if reaction != 1 && reaction != -1 {
		return errors.New("invalid reaction")
	}
	_, err := db.Exec(`INSERT INTO comment_reactions(user_id, comment_id, reaction) VALUES(?, ?, ?)
        ON CONFLICT(user_id, comment_id) DO UPDATE SET reaction = excluded.reaction, created_at = CURRENT_TIMESTAMP`, userID, commentID, reaction)
	return err
}

func ParseIDs(values []string) ([]int, error) {
	var ids []int
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			continue
		}
		id, err := strconv.Atoi(value)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}
