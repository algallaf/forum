package handlers

import (
	"forum/auth"
	"net/http"
	"fmt"
)

func Login(w http.ResponseWriter, r *http.Request) {
	if r.Method	!= http.MethodPost {
		http.Error(w,"Invallid method",http.StatusMethodNotAllowed)
		return
	}
	username := r.FormValue("username")
	password := r.FormValue("password")
	user, ok := users[username] 
	if !ok || !auth.CheckPasswordHash(password, user.PasswordHash) {
		http.Error(w, "Invalid username or password",http.StatusUnauthorized)
		return
	}
	fmt.Fprintln(w, "login successful")
}