package handlers

import (
	"forum/auth"
	"forum/models"
	"html/template"
	"net/http"
	"path/filepath"
	"time"
)

var users = map[string]models.User{}
var nextUserID = 1

type authPageData struct {
	Mode     string
	Title    string
	User     *auth.SessionUser
	Email    string
	Username string
	Error    string
	Flash    string
}

func renderAuthPage(w http.ResponseWriter, mode string, data authPageData) {
	baseFile := filepath.Join("templates", "base.html")
	templateFile := filepath.Join("templates", "login.html")
	if mode == "register" {
		templateFile = filepath.Join("templates", "register.html")
	}

	data.Mode = mode
	if mode == "register" {
		data.Title = "Register"
	} else {
		data.Title = "Login"
	}

	tmpl, err := template.ParseFiles(baseFile, templateFile)
	if err != nil {
		http.Error(w, "could not load auth page: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if err := tmpl.ExecuteTemplate(w, "base", data); err != nil {
		http.Error(w, "could not render auth page: "+err.Error(), http.StatusInternalServerError)
	}
}

func Register(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		renderAuthPage(w, "register", authPageData{})
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "invalid method", http.StatusMethodNotAllowed)
		return
	}

	email := r.FormValue("email")
	username := r.FormValue("username")
	password := r.FormValue("password")
	if email == "" || username == "" || len(username) < 4 || len(password) < 8 {
		renderAuthPage(w, "register", authPageData{Email: email, Username: username, Error: "Email, username, and password are required"})
		return
	}
	if _, ok := users[email]; ok {
		renderAuthPage(w, "register", authPageData{Email: email, Username: username, Error: "Email already registered"})
		return
	}
	for _, u := range users {
		if u.Username == username {
			renderAuthPage(w, "register", authPageData{Email: email, Username: username, Error: "Username already taken"})
			return
		}
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	users[email] = models.User{
		ID:           nextUserID,
		Email:        email,
		Username:     username,
		PasswordHash: hash,
		CreatedAt:    time.Now(),
	}
	nextUserID++
	auth.CreateSession(w, users[email].ID, username)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
