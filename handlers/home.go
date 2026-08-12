package handlers

import (
	"html/template"
	"net/http"

	"forum/auth"
	"forum/db"
	"forum/models"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	view := r.URL.Query().Get("view")
	var posts []models.Post
	var err error

	user, _ := auth.GetUserFromSession(r)

	switch view {
	case "mine":
		if user == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		posts, err = db.PostsByUser(dbConn, user.UserID)
	case "liked":
		if user == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		posts, err = db.PostsLikedByUser(dbConn, user.UserID)
	default:
		posts, err = listPosts(0, 0, "")
	}
	if err != nil {
		http.Error(w, "could not load posts", http.StatusInternalServerError)
		return
	}

	data := struct {
		Title string
		User  *auth.SessionUser
		Posts []models.Post
		View  string
		Error string
		Flash string
	}{
		Title: "Home",
		User:  user,
		Posts: posts,
		View:  view,
	}

	tmpl, err := template.ParseFiles("templates/base.html", "templates/home.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := tmpl.ExecuteTemplate(w, "base", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
