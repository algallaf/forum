package handlers

import (
	"database/sql"
	"errors"

	"forum/db"
	"forum/models"
)

var dbConn *sql.DB

func SetDB(conn *sql.DB) {
	dbConn = conn
}

func InitDB() error {
	if dbConn == nil {
		return errors.New("database not initialized")
	}
	return db.InitDB(dbConn)
}

func listPosts(_ int, _ int, _ string) ([]models.Post, error) {
	if dbConn == nil {
		return nil, errors.New("database not initialized")
	}
	return db.ListPosts(dbConn)
}
