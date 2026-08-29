package handlers

import (
	"forum/auth"
	"forum/models"
	"html/template"
	"net/http"
	"path/filepath"
	"strings"
)

type authPageData struct {
	Mode     string
	Title    string
	User     *auth.SessionUser
	Email    string
	Username string
	Error    string
	Flash    string
}

func renderAuthPage(w http.ResponseWriter, r *http.Request, mode string, data authPageData) {
	user, _ := auth.GetUserFromSession(r)
	data.User = user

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
		RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "could not load auth page: "+err.Error())
		return
	}
	if err := tmpl.ExecuteTemplate(w, "base", data); err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "could not render auth page: "+err.Error())
	}
}

func Register(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		renderAuthPage(w, r, "register", authPageData{})
		return
	}

	if r.Method != http.MethodPost {
		RenderErrorPage(w, r, http.StatusMethodNotAllowed, http.StatusText(http.StatusMethodNotAllowed), "invalid method")
		return
	}

	email := strings.TrimSpace(strings.ToLower(r.FormValue("email")))
	username := r.FormValue("username")
	password := r.FormValue("password")
	if email == "" || username == "" || len(username) < 4 || len(password) < 8 {
		renderAuthPage(w, r, "register", authPageData{Email: email, Username: username, Error: "Email, username, and password are required"})
		return
	}
	if err := auth.ValidatePassword(password); err != nil {
		renderAuthPage(w, r, "register", authPageData{Email: email, Username: username, Error: "Password does not meet the requirements"})
		return
	}
	existing, err := models.GetUserByEmail(dbConn, email)
	if err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "internal server error")
		return
	}
	if existing != nil {
		renderAuthPage(w, r, "register", authPageData{Email: email, Username: username, Error: "Email already registered"})
		return
	}

	existing, err = models.GetUserByUsername(dbConn, username)
	if err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "internal server error")
		return
	}
	if existing != nil {
		renderAuthPage(w, r, "register", authPageData{Email: email, Username: username, Error: "Username already taken"})
		return
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "internal server error")
		return
	}

	userID, err := models.CreateUser(dbConn, email, username, hash)
	if err != nil {
		renderAuthPage(w, r, "register", authPageData{Email: email, Username: username, Error: err.Error()})
		return
	}

	auth.CreateSession(w, userID, username)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
