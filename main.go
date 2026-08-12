package main

import (
	"database/sql"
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

	
	mux:=http.NewServeMux()
	mux.HandleFunc("/", handlers.HomeHandler)
	mux.HandleFunc("/register",handlers.Register)
	mux.HandleFunc("/login",handlers.Login)
	mux.HandleFunc("/logout",handlers.Logout)
	mux.HandleFunc("/protected",handlers.Whoami)
   srv := http.Server{
	Addr: ":8080",
	Handler: mux,
   }
   log.Println("listening on :8080")
   srv.ListenAndServe()
}
