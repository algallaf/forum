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
		http.Error(w, "invalid method", http.StatusMethodNotAllowed)
		return
	}

	// Get post ID and reaction from the URL
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/posts/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		http.Error(w, "invalid post reaction path", http.StatusBadRequest)
		return
	}

	// Convert post ID to integer
	postID, err := strconv.Atoi(parts[0])
	if err != nil {
		http.Error(w, "invalid post id", http.StatusBadRequest)
		return
	}

	// Get the reaction type
	value := parts[1]
	if value != "like" && value != "dislike" {
		http.Error(w, "invalid reaction", http.StatusBadRequest)
		return
	}

	// Check if user is logged in
	user, err := auth.GetUserFromSession(r)
	if err != nil || user == nil {
		http.Error(w, "authentication required", http.StatusUnauthorized)
		return
	}

	// Check if the post exists
	exists, err := db.PostExists(dbConn, postID)
	if err != nil {
		http.Error(w, "could not verify post", http.StatusInternalServerError)
		return
	}
	if !exists {
		http.Error(w, "post not found", http.StatusNotFound)
		return
	}

	// Save the reaction
	if err := db.SetPostReaction(dbConn, user.UserID, postID, value); err != nil {
		http.Error(w, "could not save reaction", http.StatusInternalServerError)
		return
	}

	fmt.Fprintln(w, "reaction saved")
}

func CommentReactionHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "invalid method", http.StatusMethodNotAllowed)
		return
	}

	// Get comment ID and reaction from the URL
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/comments/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		http.Error(w, "invalid comment reaction path", http.StatusBadRequest)
		return
	}

	// Convert comment ID to integer
	commentID, err := strconv.Atoi(parts[0])
	if err != nil {
		http.Error(w, "invalid comment id", http.StatusBadRequest)
		return
	}

	// Get the reaction type
	value := parts[1]
	if value != "like" && value != "dislike" {
		http.Error(w, "invalid reaction", http.StatusBadRequest)
		return
	}

	// Check if user is logged in
	user, err := auth.GetUserFromSession(r)
	if err != nil || user == nil {
		http.Error(w, "authentication required", http.StatusUnauthorized)
		return
	}

	// Check if the comment exists
	exists, err := db.CommentExists(dbConn, commentID)
	if err != nil {
		http.Error(w, "could not verify comment", http.StatusInternalServerError)
		return
	}
	if !exists {
		http.Error(w, "comment not found", http.StatusNotFound)
		return
	}

	// Save the reaction
	if err := db.SetCommentReaction(dbConn, user.UserID, commentID, value); err != nil {
		http.Error(w, "could not save reaction", http.StatusInternalServerError)
		return
	}

	fmt.Fprintln(w, "reaction saved")
}

func VoteHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "invalid method", http.StatusMethodNotAllowed)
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
		http.Error(w, "invalid vote target", http.StatusBadRequest)
		return
	}

	// Check the vote action
	if action != "like" && action != "dislike" {
		http.Error(w, "invalid vote action", http.StatusBadRequest)
		return
	}

	// Convert ID to integer
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	// Save the vote
	switch target {
	case "post":
		if err := db.SetPostReaction(dbConn, user.UserID, id, action); err != nil {
			http.Error(w, "could not save reaction", http.StatusInternalServerError)
			return
		}
	case "comment":
		if err := db.SetCommentReaction(dbConn, user.UserID, id, action); err != nil {
			http.Error(w, "could not save reaction", http.StatusInternalServerError)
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
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get the logged-in user
	user, _ := auth.GetUserFromSession(r)

	// Load the templates
	tmpl, err := template.ParseFiles("templates/base.html", "templates/home.html")
	if err != nil {
		http.Error(w, "could not load template", http.StatusInternalServerError)
		return
	}

	// Handle the category page
	handler := CategoryFilterHandler(dbConn, tmpl, user)
	handler(w, r)
}