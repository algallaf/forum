package handlers

import (
	"html/template"
	"net/http"

	"forum/auth"
)

// RenderErrorPage renders a friendly error page using templates/error.html
func RenderErrorPage(w http.ResponseWriter, r *http.Request, status int, title, message string) {
	user, _ := auth.GetUserFromSession(r)

	data := struct {
		Title     string
		User      *auth.SessionUser
		Error     string
		Flash     string
		ErrorCode int
	}{
		Title:     title,
		User:      user,
		Error:     message,
		ErrorCode: status,
	}

	tmpl, err := template.ParseFiles("templates/base.html", "templates/error.html")
	if err != nil {
		http.Error(w, "could not load error template", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := tmpl.ExecuteTemplate(w, "base", data); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
