package handlers

import (
	"forum/auth"
	"forum/models"
	"net/http"
)

func Login(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		renderAuthPage(w, r, "login", authPageData{})
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "invalid method", http.StatusMethodNotAllowed)
		return
	}

	email := r.FormValue("email")
	password := r.FormValue("password")
	if email == "" || password == "" {
		renderAuthPage(w, r, "login", authPageData{Email: email, Error: "Email and password are required"})
		return
	}

	user, err := models.GetUserByEmail(dbConn, email)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if user == nil || !auth.CheckPasswordHash(password, user.PasswordHash) {
		renderAuthPage(w, r, "login", authPageData{Email: email, Error: "Invalid email or password"})
		return
	}
	auth.CreateSession(w, user.ID, user.Username)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
