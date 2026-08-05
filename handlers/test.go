package handlers

import (
	"forum/auth"
	"fmt"
	"net/http"
)

func Whoami(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromSession(r)
	if err != nil {
		fmt.Fprintln(w, "not logged in")
		return
	}
	fmt.Fprintf(w, "logged in as %s (id %d)\n", user.Username, user.UserID)
}