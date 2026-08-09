package handlers

import (
	"database/sql"
	"fmt"
	"forum/auth"
	"net/http"
)

func Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "invalid method", http.StatusMethodNotAllowed)
		return
	}
	username := r.FormValue("username")
	password := r.FormValue("password")
	if len(username) < 6 || len(password) < 8 {
		http.Error(w, "invalid username or password", http.StatusNotAcceptable)
		return
	}

	var existing int
	err := dbConn.QueryRow(`SELECT 1 FROM users WHERE username = ?`, username).Scan(&existing)
	if err == nil {
		http.Error(w, "username already exists", http.StatusConflict)
		return
	} else if err != sql.ErrNoRows {
		http.Error(w, "could not register user", http.StatusInternalServerError)
		return
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	res, err := dbConn.Exec(`INSERT INTO users (email, username, password_hash) VALUES (?, ?, ?)`, "", username, hash)
	if err != nil {
		http.Error(w, "could not register user", http.StatusInternalServerError)
		return
	}
	userID, err := res.LastInsertId()
	if err != nil {
		http.Error(w, "could not register user", http.StatusInternalServerError)
		return
	}

	auth.CreateSession(w, int(userID), username)
	fmt.Fprintln(w, "user registered successfully")
}
