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
	if r.Method != http.MethodPost {
		http.Error(w, "invalid method", http.StatusMethodNotAllowed)
		return
	}

	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/posts/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		http.Error(w, "invalid post reaction path", http.StatusBadRequest)
		return
	}

	postID, err := strconv.Atoi(parts[0])
	if err != nil {
		http.Error(w, "invalid post id", http.StatusBadRequest)
		return
	}
	value := parts[1]
	if value != "like" && value != "dislike" {
		http.Error(w, "invalid reaction", http.StatusBadRequest)
		return
	}

	user, err := auth.GetUserFromSession(r)
	if err != nil || user == nil {
		http.Error(w, "authentication required", http.StatusUnauthorized)
		return
	}

	exists, err := db.PostExists(dbConn, postID)
	if err != nil {
		http.Error(w, "could not verify post", http.StatusInternalServerError)
		return
	}
	if !exists {
		http.Error(w, "post not found", http.StatusNotFound)
		return
	}

	if err := db.SetPostReaction(dbConn, user.UserID, postID, value); err != nil {
		http.Error(w, "could not save reaction", http.StatusInternalServerError)
		return
	}

	fmt.Fprintln(w, "reaction saved")
}

func CommentReactionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "invalid method", http.StatusMethodNotAllowed)
		return
	}

	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/comments/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		http.Error(w, "invalid comment reaction path", http.StatusBadRequest)
		return
	}

	commentID, err := strconv.Atoi(parts[0])
	if err != nil {
		http.Error(w, "invalid comment id", http.StatusBadRequest)
		return
	}
	value := parts[1]
	if value != "like" && value != "dislike" {
		http.Error(w, "invalid reaction", http.StatusBadRequest)
		return
	}

	user, err := auth.GetUserFromSession(r)
	if err != nil || user == nil {
		http.Error(w, "authentication required", http.StatusUnauthorized)
		return
	}

	exists, err := db.CommentExists(dbConn, commentID)
	if err != nil {
		http.Error(w, "could not verify comment", http.StatusInternalServerError)
		return
	}
	if !exists {
		http.Error(w, "comment not found", http.StatusNotFound)
		return
	}

	if err := db.SetCommentReaction(dbConn, user.UserID, commentID, value); err != nil {
		http.Error(w, "could not save reaction", http.StatusInternalServerError)
		return
	}

	fmt.Fprintln(w, "reaction saved")
}

func VoteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "invalid method", http.StatusMethodNotAllowed)
		return
	}

	user, err := auth.GetUserFromSession(r)
	if err != nil || user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	target := r.FormValue("target")
	idStr := r.FormValue("id")
	action := r.FormValue("action")
	if target != "post" && target != "comment" {
		http.Error(w, "invalid vote target", http.StatusBadRequest)
		return
	}
	if action != "like" && action != "dislike" {
		http.Error(w, "invalid vote action", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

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

	redirectURL := r.Header.Get("Referer")
	if redirectURL == "" {
		redirectURL = "/"
	}
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

func CategoryPostsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, _ := auth.GetUserFromSession(r)

	tmpl, err := template.ParseFiles("templates/base.html", "templates/home.html")
	if err != nil {
		http.Error(w, "could not load template", http.StatusInternalServerError)
		return
	}

	handler := CategoryFilterHandler(dbConn, tmpl, user)
	handler(w, r)
}
