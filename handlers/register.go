package handlers

import (
	"fmt"
	"forum/auth"
	"forum/models"
	"net/http"
	"time"
)

var users = map[string]models.User{}
var nextUserID = 1

func Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invallid method", http.StatusMethodNotAllowed)
		return
	}
	username := r.FormValue("username")
	password := r.FormValue("password")
	if len(username) < 6 || len(password) < 8 {
		http.Error(w, "Invalid username or password", http.StatusNotAcceptable)
		return
	}
	if _, ok := users[username]; ok {
		http.Error(w, "username already exists", http.StatusConflict)
		return
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	users[username] = models.User{
		ID:           nextUserID,
		Username:     username,
		PasswordHash: hash,
		CreatedAt:    time.Now(),
	}
	nextUserID++
	fmt.Fprintln(w, "user registered successfully")
}
