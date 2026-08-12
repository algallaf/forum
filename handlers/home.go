package handlers

import (
	"net/http"
	"text/template"

	"forum/models"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	posts, err := listPosts(0, 0, "")
	if err != nil {
		http.Error(w, "could not load posts", http.StatusInternalServerError)
		return
	}

	data := struct {
		Posts []models.Post
	}{Posts: posts}

	tmpl, err := template.ParseFiles("templates/home.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
