package main

import (
	"database/sql"
	"forum/auth"
	"forum/handlers"
	"log"
	"net/http"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./forum.db"
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	handlers.SetDB(db)
	if err := handlers.InitDB(); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", handlers.HomeHandler)
	mux.HandleFunc("/register", handlers.Register)
	mux.HandleFunc("/login", handlers.Login)
	mux.HandleFunc("/logout", handlers.Logout)
	mux.HandleFunc("/protected", handlers.Whoami)
	mux.HandleFunc("/posts/", handlers.PostReactionHandler)
	mux.HandleFunc("/comments/", handlers.CommentReactionHandler)
	mux.HandleFunc("/comment", handlers.AddCommentHandler)
	mux.HandleFunc("/create-post", handlers.CreatePostHandler)
	mux.HandleFunc("/post", handlers.ViewPostHandler)
	mux.HandleFunc("/category/", handlers.CategoryPostsHandler)
	mux.HandleFunc("/my-posts", auth.RequireAuth(func(w http.ResponseWriter, r *http.Request, user *auth.SessionUser) {
		handlers.MyPostsHandler(w, r, user)
	}))
	mux.HandleFunc("/liked", auth.RequireAuth(func(w http.ResponseWriter, r *http.Request, user *auth.SessionUser) {
		handlers.LikedPostsHandler(w, r, user)
	}))

	srv := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
	log.Println("listening on :8080")
	srv.ListenAndServe()
}
