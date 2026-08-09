package models

import "time"

type User struct {
	UserID       int
	Email        string
	Username     string
	PasswordHash string
	CreatedAt    time.Time
}

type Post struct {
	ID           int
	UserID       int
	Title        string
	Body         string
	CategoryID   int
	CategoryName string
	CreatedAt    time.Time
	Likes        int
	Dislikes     int
}

type Comment struct {
	ID        int
	PostID    int
	UserID    int
	Body      string
	CreatedAt time.Time
	Likes     int
	Dislikes  int
}

type Category struct {
	CatID int
	Name  string
}

// Reaction value constants — keep these as the single source of truth
// so handlers and db layer never hardcode "like"/"dislike" strings differently.
const (
	ReactionLike    = "like"
	ReactionDislike = "dislike"
)
