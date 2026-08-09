package handlers

import (
	"net/http"

	"forum/auth"
)

/*
========================
ADD COMMENT
========================
*/
func AddCommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	user, err := auth.GetUserFromSession(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	postID := r.FormValue("post_id")
	content := r.FormValue("content")

	if postID == "" || content == "" {
		http.Redirect(w, r, "/post?id="+postID, http.StatusSeeOther)
		return
	}

	_, err = dbConn.Exec(`
		INSERT INTO comments (post_id, user_id, body)
		VALUES (?, ?, ?)
	`, postID, user.UserID, content)

	if err != nil {
		http.Error(w, "DB error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/post?id="+postID, http.StatusSeeOther)
}
