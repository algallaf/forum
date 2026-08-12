package handlers

import (
	"fmt"
	"forum/auth"
	"net/http"
)

func Logout(w http.ResponseWriter, r *http.Request) {
	auth.Logout(w, r)
	fmt.Fprintln(w, "logged out")
}
