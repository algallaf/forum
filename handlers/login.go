package handlers

import (
	"database/sql"
	"fmt"
	"forum/auth"
	"net/http"
)

func Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "invalid method", http.StatusMethodNotAllowed)
		return
	}
	username := r.FormValue("username")
	password := r.FormValue("password")
	if username == "" || password == "" {
		http.Error(w, "invalid username or password", http.StatusBadRequest)
		return
	}

	var userID int
	var storedHash string
	err := dbConn.QueryRow(`SELECT user_id, password_hash FROM users WHERE username = ?`, username).Scan(&userID, &storedHash)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "invalid username or password", http.StatusUnauthorized)
			return
		}
		http.Error(w, "could not authenticate", http.StatusInternalServerError)
		return
	}
	if !auth.CheckPasswordHash(password, storedHash) {
		http.Error(w, "invalid username or password", http.StatusUnauthorized)
		return
	}

	auth.CreateSession(w, userID, username)
	fmt.Fprintln(w, "login successful")
}
