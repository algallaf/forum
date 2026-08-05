package models

import "time"

type User struct {
	UserID       int
	Email        string
	Username     string
	PasswordHash string
	CreatedAt    time.Time
}