package handlers

import (
	"fmt"
	"forum/auth"
	"net/http"
)

func Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invallid method", http.StatusMethodNotAllowed)
		return
	}
	username := r.FormValue("username")
	password := r.FormValue("password")
	user, ok := users[username]
	if !ok || !auth.CheckPasswordHash(password, user.PasswordHash) {
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}
	auth.CreateSession(w, user.ID, user.Username)
	fmt.Fprintln(w, "login successful")
}
