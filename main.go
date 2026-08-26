package main

import (
	"database/sql"
	"forum/handlers"
	"log"
	"net/http"
	"os"
	"github.com/pressly/goose/v3"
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


	// Run goose migrations (creates schema + seed data from migrations/)
	if err := goose.SetDialect("sqlite3"); err != nil {
		log.Fatal(err)
	}
	if err := goose.Up(db, "migrations"); err != nil {
		log.Fatal(err)
	}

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
	mux.HandleFunc("/category/", handlers.CategoryPostsHandler)
	mux.HandleFunc("/post/new", handlers.CreatePostHandler)
	mux.HandleFunc("/post", handlers.ViewPostHandler)
	mux.HandleFunc("/comment/new", handlers.AddCommentHandler)
	mux.HandleFunc("/vote", handlers.VoteHandler)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	srv := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
	log.Println("listening on :8080")
	srv.ListenAndServe()
}
