package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"forum/auth"
	"forum/db"
)

func PostReactionHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow POST requests
	if r.Method != http.MethodPost {
		RenderErrorPage(w, r, http.StatusMethodNotAllowed, http.StatusText(http.StatusMethodNotAllowed), "invalid method")
		return
	}

	// Get post ID and reaction from the URL
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/posts/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		RenderErrorPage(w, r, http.StatusBadRequest, http.StatusText(http.StatusBadRequest), "invalid post reaction path")
		return
	}

	// Convert post ID to integer
	postID, err := strconv.Atoi(parts[0])
	if err != nil {
		RenderErrorPage(w, r, http.StatusBadRequest, http.StatusText(http.StatusBadRequest), "invalid post id")
		return
	}

	// Get the reaction type
	value := parts[1]
	if value != "like" && value != "dislike" {
		RenderErrorPage(w, r, http.StatusBadRequest, http.StatusText(http.StatusBadRequest), "invalid reaction")
		return
	}

	// Check if user is logged in
	user, err := auth.GetUserFromSession(r)
	if err != nil || user == nil {
		RenderErrorPage(w, r, http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized), "authentication required")
		return
	}

	// Check if the post exists
	exists, err := db.PostExists(dbConn, postID)
	if err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "could not verify post")
		return
	}
	if !exists {
		RenderErrorPage(w, r, http.StatusNotFound, http.StatusText(http.StatusNotFound), "post not found")
		return
	}

	// Save the reaction
	if err := db.SetPostReaction(dbConn, user.UserID, postID, value); err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "could not save reaction")
		return
	}

	fmt.Fprintln(w, "reaction saved")
}

func CommentReactionHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow POST requests
	if r.Method != http.MethodPost {
		RenderErrorPage(w, r, http.StatusMethodNotAllowed, http.StatusText(http.StatusMethodNotAllowed), "invalid method")
		return
	}

	// Get comment ID and reaction from the URL
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/comments/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		RenderErrorPage(w, r, http.StatusBadRequest, http.StatusText(http.StatusBadRequest), "invalid comment reaction path")
		return
	}

	// Convert comment ID to integer
	commentID, err := strconv.Atoi(parts[0])
	if err != nil {
		RenderErrorPage(w, r, http.StatusBadRequest, http.StatusText(http.StatusBadRequest), "invalid comment id")
		return
	}

	// Get the reaction type
	value := parts[1]
	if value != "like" && value != "dislike" {
		RenderErrorPage(w, r, http.StatusBadRequest, http.StatusText(http.StatusBadRequest), "invalid reaction")
		return
	}

	// Check if user is logged in
	user, err := auth.GetUserFromSession(r)
	if err != nil || user == nil {
		RenderErrorPage(w, r, http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized), "authentication required")
		return
	}

	// Check if the comment exists
	exists, err := db.CommentExists(dbConn, commentID)
	if err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "could not verify comment")
		return
	}
	if !exists {
		RenderErrorPage(w, r, http.StatusNotFound, http.StatusText(http.StatusNotFound), "comment not found")
		return
	}

	// Save the reaction
	if err := db.SetCommentReaction(dbConn, user.UserID, commentID, value); err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "could not save reaction")
		return
	}

	fmt.Fprintln(w, "reaction saved")
}

func VoteHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow POST requests
	if r.Method != http.MethodPost {
		RenderErrorPage(w, r, http.StatusMethodNotAllowed, http.StatusText(http.StatusMethodNotAllowed), "invalid method")
		return
	}

	// Check if user is logged in
	user, err := auth.GetUserFromSession(r)
	if err != nil || user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Get vote information from the form
	target := r.FormValue("target")
	idStr := r.FormValue("id")
	action := r.FormValue("action")

	// Check the vote target
	if target != "post" && target != "comment" {
		RenderErrorPage(w, r, http.StatusBadRequest, http.StatusText(http.StatusBadRequest), "invalid vote target")
		return
	}

	// Check the vote action
	if action != "like" && action != "dislike" {
		RenderErrorPage(w, r, http.StatusBadRequest, http.StatusText(http.StatusBadRequest), "invalid vote action")
		return
	}

	// Convert ID to integer
	id, err := strconv.Atoi(idStr)
	if err != nil {
		RenderErrorPage(w, r, http.StatusBadRequest, http.StatusText(http.StatusBadRequest), "invalid id")
		return
	}

	// Save the vote
	switch target {
	case "post":
		if err := db.SetPostReaction(dbConn, user.UserID, id, action); err != nil {
			RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "could not save reaction")
			return
		}
	case "comment":
		if err := db.SetCommentReaction(dbConn, user.UserID, id, action); err != nil {
			RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "could not save reaction")
			return
		}
	}

	// Go back to the previous page
	redirectURL := r.Header.Get("Referer")
	if redirectURL == "" {
		redirectURL = "/"
	}
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

func CategoryPostsHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow GET requests
	if r.Method != http.MethodGet {
		RenderErrorPage(w, r, http.StatusMethodNotAllowed, http.StatusText(http.StatusMethodNotAllowed), "method not allowed")
		return
	}

	// Get the logged-in user
	user, _ := auth.GetUserFromSession(r)

	// Load the templates
	tmpl, err := template.ParseFiles("templates/base.html", "templates/home.html")
	if err != nil {
		RenderErrorPage(w, r, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "could not load template")
		return
	}

	// Handle the category page
	handler := CategoryFilterHandler(dbConn, tmpl, user)
	handler(w, r)
}
