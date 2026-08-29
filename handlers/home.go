package handlers

import (
	"html/template"
	"net/http"
	"strconv"

	"forum/auth"
	"forum/db"
	"forum/models"
)

type categoryOption struct {
	models.Category
	Checked bool
}

func toCategoryOptions(cats []models.Category, selected []int) []categoryOption {
	selectedSet := make(map[int]bool, len(selected))
	for _, id := range selected {
		selectedSet[id] = true
	}
	opts := make([]categoryOption, 0, len(cats))
	for _, c := range cats {
		opts = append(opts, categoryOption{Category: c, Checked: selectedSet[c.ID]})
	}
	return opts
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		RenderErrorPage(w, r, http.StatusMethodNotAllowed, http.StatusText(http.StatusMethodNotAllowed), "method not allowed")
		return
	}

	// Only serve the root path here. Other paths should return 404.
	if r.URL.Path != "/" {
		RenderErrorPage(w, r, http.StatusNotFound, "Page not found", "The page you requested could not be found.")
		return
	}

	view := r.URL.Query().Get("view")

	catStrs := r.URL.Query()["category"]
	var selectedCategories []int
	for _, s := range catStrs {
		if v, err := strconv.Atoi(s); err == nil && v > 0 {
			selectedCategories = append(selectedCategories, v)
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
		if len(selectedCategories) > 0 {
			posts, err = db.PostsByCategory(dbConn, selectedCategories)
		} else {
			posts, err = listPosts(0, 0, "")
		}
	}
	if err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "could not load posts")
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
		Title              string
		User               *auth.SessionUser
		Posts              []models.Post
		View               string
		SelectedCategories []int
		Categories         []categoryOption
		Error              string
		Flash              string
	}{
		Title:              "Home",
		User:               user,
		Posts:              posts,
		View:               view,
		SelectedCategories: selectedCategories,
		Categories:         toCategoryOptions(cats, selectedCategories),
	}

	tmpl, err := template.ParseFiles("templates/base.html", "templates/home.html")
	if err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), err.Error())
		return
	}
	if err := tmpl.ExecuteTemplate(w, "base", data); err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), err.Error())
	}
}