package handlers

import (
	"database/sql"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"forum/auth"
	"forum/db"
	"forum/models"
)

// CategoryFilterHandler handles GET /category/{id}[,{id}...] — a comma
// separated list of IDs selects posts tagged with any of them.
func CategoryFilterHandler(conn *sql.DB, tmpl *template.Template, user *auth.SessionUser) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := strings.TrimPrefix(r.URL.Path, "/category/")
		var catIDs []int
		for _, part := range strings.Split(idStr, ",") {
			id, err := strconv.Atoi(strings.TrimSpace(part))
			if err != nil {
				RenderErrorPage(w, r, http.StatusBadRequest, http.StatusText(http.StatusBadRequest), "invalid category id")
				return
			}
			catIDs = append(catIDs, id)
		}

		posts, err := db.PostsByCategory(conn, catIDs)
		if err != nil {
			RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "internal server error")
			return
		}

		// load categories for selector
		rows, rerr := conn.Query("SELECT id, name FROM categories ORDER BY id ASC")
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
			Title:              "Category",
			User:               user,
			Posts:              posts,
			SelectedCategories: catIDs,
			Categories:         toCategoryOptions(cats, catIDs),
		}

		render(w, r, tmpl, data)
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
		RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "internal server error")
		return
	}

	// load categories for selector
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
		Title:              "My posts",
		User:               user,
		Posts:              posts,
		View:               "mine",
		SelectedCategories: nil,
		Categories:         toCategoryOptions(cats, nil),
	}

	tmpl, err := template.ParseFiles("templates/base.html", "templates/home.html")
	if err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "could not load template")
		return
	}

	if err := tmpl.ExecuteTemplate(w, "base", data); err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "internal server error")
	}
}

// LikedPostsHandler handles GET /liked — logged-in users only.
func LikedPostsHandler(w http.ResponseWriter, r *http.Request, user *auth.SessionUser) {
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	posts, err := db.PostsLikedByUser(dbConn, user.UserID)
	if err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "internal server error")
		return
	}

	// load categories for selector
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
		Title:              "Liked posts",
		User:               user,
		Posts:              posts,
		View:               "liked",
		SelectedCategories: nil,
		Categories:         toCategoryOptions(cats, nil),
	}

	tmpl, err := template.ParseFiles("templates/base.html", "templates/home.html")
	if err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "could not load template")
		return
	}

	if err := tmpl.ExecuteTemplate(w, "base", data); err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "internal server error")
	}
}

func render(w http.ResponseWriter, r *http.Request, tmpl *template.Template, data interface{}) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, "base", data); err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "internal server error")
	}
}