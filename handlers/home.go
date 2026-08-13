package handlers

import (
	"html/template"
	"net/http"
	"strconv"

	"forum/auth"
	"forum/db"
	"forum/models"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Only serve the root path here. Other paths should return 404.
	if r.URL.Path != "/" {
		RenderErrorPage(w, r, http.StatusNotFound, "Page not found", "The page you requested could not be found.")
		return
	}

	view := r.URL.Query().Get("view")
	catStr := r.URL.Query().Get("category")
	selectedCategory := 0
	if catStr != "" {
		if v, err := strconv.Atoi(catStr); err == nil {
			selectedCategory = v
		}
	}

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
		if selectedCategory > 0 {
			posts, err = db.PostsByCategory(dbConn, selectedCategory)
		} else {
			posts, err = listPosts(0, 0, "")
		}
	}
	if err != nil {
		http.Error(w, "could not load posts", http.StatusInternalServerError)
		return
	}

	// Load categories for the selector
	rows, rerr := dbConn.Query("SELECT id, name FROM categories ORDER BY id ASC")
	var cats []models.Category
	if rerr == nil {
		defer rows.Close()
		for rows.Next() {
			var c models.Category
			if err := rows.Scan(&c.ID, &c.Name); err == nil {
				cats = append(cats, c)
			}
		}
	}

	data := struct {
		Title            string
		User             *auth.SessionUser
		Posts            []models.Post
		View             string
		SelectedCategory int
		Categories       []models.Category
		Error            string
		Flash            string
	}{
		Title:            "Home",
		User:             user,
		Posts:            posts,
		View:             view,
		SelectedCategory: selectedCategory,
		Categories:       cats,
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
