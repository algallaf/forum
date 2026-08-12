package handlers

import (
	"forum/auth"
	"net/http"
)

func Login(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		renderAuthPage(w, "login", authPageData{})
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "invalid method", http.StatusMethodNotAllowed)
		return
	}

	email := r.FormValue("email")
	password := r.FormValue("password")
	if email == "" || password == "" {
		renderAuthPage(w, "login", authPageData{Email: email, Error: "Email and password are required"})
		return
	}

	user, ok := users[email]
	if !ok || !auth.CheckPasswordHash(password, user.PasswordHash) {
		renderAuthPage(w, "login", authPageData{Email: email, Error: "Invalid email or password"})
		return
	}
	auth.CreateSession(w, user.ID, user.Username)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
