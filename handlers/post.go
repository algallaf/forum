package handlers

import (
	"html/template"
	"net/http"
	"strconv"

	"forum/auth"
	"forum/db"
	"forum/models"
)

var tmpl = template.Must(template.ParseGlob("templates/*.html"))

/*
========================
CREATE POST
========================
*/
func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromSession(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	if r.Method == http.MethodGet {
		rows, err := dbConn.Query("SELECT id, name FROM categories")
		if err != nil {
			RenderErrorPage(w, r, http.StatusInternalServerError, "Database error", "Could not load categories.")
			return
		}
		defer rows.Close()

		var cats []models.Category

		for rows.Next() {
			var c models.Category

			if err := rows.Scan(&c.ID, &c.Name); err != nil {
				RenderErrorPage(w, r, http.StatusInternalServerError, "Database error", "Could not read category data.")
			}

			cats = append(cats, c)
		}

		if err := rows.Err(); err != nil {
			RenderErrorPage(w, r, http.StatusInternalServerError, "Database error", "Could not load categories.")
			return
		}

		data := struct {
			Title      string
			User       *auth.SessionUser
			Categories []models.Category
			Error      string
			Flash      string
		}{
			Title:      "Create Post",
			User:       user,
			Categories: cats,
		}

		t, err := template.ParseFiles("templates/base.html", "templates/create_post.html")
		if err != nil {
			RenderErrorPage(w, r, http.StatusInternalServerError, "Template error", "Could not load create post template.")
			return
		}
		if err := t.ExecuteTemplate(w, "base", data); err != nil {
			RenderErrorPage(w, r, http.StatusInternalServerError, "Template error", "Could not render create post page.")
		}
		return
	}

	if r.Method == http.MethodPost {
		title := r.FormValue("title")
		body := r.FormValue("body")
		categoryValues := r.Form["categories"]

		if title == "" || body == "" || len(categoryValues) == 0 {
			RenderErrorPage(w, r, http.StatusBadRequest, "Missing fields", "Please provide a title, body, and at least one category.")
			return
		}

		categoryIDs := make([]int, 0, len(categoryValues))
		for _, categoryValue := range categoryValues {
			categoryID, err := strconv.Atoi(categoryValue)
			if err != nil {
				RenderErrorPage(w, r, http.StatusBadRequest,"Invalid category", "One of the selected categories is invalid.")
				return
			}
			categoryIDs = append(categoryIDs, categoryID)
		}

		_, err = db.CreatePost(dbConn, user.UserID, title, body, categoryIDs)
		if err != nil {
			RenderErrorPage(w, r, http.StatusBadRequest, "Could not create post", "There was a problem creating your post. Please try again.")
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

/*
========================
VIEW POST + COMMENTS
========================
*/
func ViewPostHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		RenderErrorPage(w, r, http.StatusBadRequest, "Invalid post", "Invalid post ID")
		return
	}

	posts, err := db.ListPosts(dbConn)
	if err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, "Database error", "Could not load posts from the database.")
		return
	}

	var post models.Post

	for _, p := range posts {
		if p.ID == id {
			post = p
			break
		}
	}

	if post.ID == 0 {
		RenderErrorPage(w, r, http.StatusNotFound, "Post not found", "The post you requested does not exist.")
		return
	}

	rows, err := dbConn.Query(`
    SELECT
        c.id,
        c.post_id,
        c.user_id,
        c.body,
        c.created_at,
        COALESCE(SUM(CASE WHEN cr.reaction_type = 'like' THEN 1 ELSE 0 END), 0),
        COALESCE(SUM(CASE WHEN cr.reaction_type = 'dislike' THEN 1 ELSE 0 END), 0)
    FROM comments c
    LEFT JOIN comment_reactions cr
        ON cr.comment_id = c.id
    WHERE c.post_id = ?
    GROUP BY
        c.id,
        c.post_id,
        c.user_id,
        c.body,
        c.created_at
    ORDER BY c.created_at ASC
`, id)

	if err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, "Database error", "Could not load comments for this post.")
		return
	}
	defer rows.Close()

	var comments []models.Comment

	for rows.Next() {
		var c models.Comment

		if err := rows.Scan(
			&c.ID,
			&c.PostID,
			&c.UserID,
			&c.Body,
			&c.CreatedAt,
			&c.Likes,
			&c.Dislikes,
		); err != nil {
			RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "DB error")
			return
		}

		comments = append(comments, c)
	}

	if err := rows.Err(); err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, "Database error", "Could not load comments for this post.")
		return
	}

	// Get the currently logged-in user.
	// If the visitor is not logged in, user will simply be nil.
	user, _ := auth.GetUserFromSession(r)

	// Data sent to the templates.
	data := struct {
		Title    string
		User     *auth.SessionUser
		Post     models.Post
		Comments []models.Comment
		Error    string
		Flash    string
	}{
		Title:    post.Title,
		User:     user,
		Post:     post,
		Comments: comments,
	}

	// Load base.html and post.html together.
	t, err := template.ParseFiles(
		"templates/base.html",
		"templates/post.html",
	)
	if err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, "Template error", "Could not load post template.")
		return
	}

	// base.html contains {{define "base"}}
	// and inside it loads {{template "content" .}}
	if err := t.ExecuteTemplate(w, "base", data); err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, "Template error", "Could not render post page.")
		return
	}
}
