package handlers

import (
	"database/sql"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"forum/auth"
	"forum/db"
)

// CategoryFilterHandler handles GET /category/{id}
func CategoryFilterHandler(conn *sql.DB, tmpl *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := strings.TrimPrefix(r.URL.Path, "/category/")
		catID, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "invalid category id", http.StatusBadRequest)
			return
		}

		posts, err := db.PostsByCategory(conn, catID)
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		render(w, tmpl, "post_list.html", posts)
	}
}

// MyPostsHandler handles GET /my-posts — logged-in users only.
func MyPostsHandler(w http.ResponseWriter, r *http.Request, user *auth.SessionUser) {
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	posts, err := db.PostsByUser(dbConn, user.UserID)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("templates/home.html")
	if err != nil {
		http.Error(w, "could not load template", http.StatusInternalServerError)
		return
	}

	render(w, tmpl, "post_list.html", posts)
}

// LikedPostsHandler handles GET /liked — logged-in users only.
func LikedPostsHandler(w http.ResponseWriter, r *http.Request, user *auth.SessionUser) {
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	posts, err := db.PostsLikedByUser(dbConn, user.UserID)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("templates/home.html")
	if err != nil {
		http.Error(w, "could not load template", http.StatusInternalServerError)
		return
	}

	render(w, tmpl, "post_list.html", posts)
}

func render(w http.ResponseWriter, tmpl *template.Template, _ string, data interface{}) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
