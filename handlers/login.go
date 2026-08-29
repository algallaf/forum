package handlers

import (
	"forum/auth"
	"forum/models"
	"net/http"
)

func Login(w http.ResponseWriter, r *http.Request) {
	// Show login page
	if r.Method == http.MethodGet {
		renderAuthPage(w, r, "login", authPageData{})
		return
	}

	// Allow only POST
	if r.Method != http.MethodPost {
		RenderErrorPage(w, r, http.StatusMethodNotAllowed, http.StatusText(http.StatusMethodNotAllowed), "invalid method")
		return
	}

	// Get email and password
	email := r.FormValue("email")
	password := r.FormValue("password")

	// Check required fields
	if email == "" || password == "" {
		renderAuthPage(w, r, "login", authPageData{Email: email, Error: "Email and password are required"})
		return
	}

	// Find user by email
	user, err := models.GetUserByEmail(dbConn, email)
	if err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "internal server error")
		return
	}

	// Check user and password
	if user == nil || !auth.CheckPasswordHash(password, user.PasswordHash) {
		renderAuthPage(w, r, "login", authPageData{Email: email, Error: "Invalid email or password"})
		return
	}

	// Create user session
	auth.CreateSession(w, user.ID, user.Username)

	// Redirect to home page
	http.Redirect(w, r, "/", http.StatusSeeOther)
}