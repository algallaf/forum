package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"time"
)

type SessionUser struct {
	UserID   int
	Username string
}

type sessionData struct {
	SessionUser
	ExpiresAt time.Time
}

var sessions = map[string]sessionData{} // token => session data
var ErrNoSession = errors.New("no valid session")

func generateToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// CreateSession stores a new session and sets the cookie on the response.
func CreateSession(w http.ResponseWriter, userID int, username string) {
	for token, data := range sessions {
		if data.UserID == userID {
			delete(sessions, token)
		}
	}
	token := generateToken()
	expires := time.Now().Add(24 * time.Hour)

	sessions[token] = sessionData{
		SessionUser: SessionUser{UserID: userID, Username: username},
		ExpiresAt:   expires,
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    token,
		Expires:  expires,
		Path:     "/",
		HttpOnly: true,
	})
}

// GetUserFromSession returns the logged-in user, or ErrNoSession for
// guests / expired / invalid sessions.
func GetUserFromSession(r *http.Request) (*SessionUser, error) {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		return nil, ErrNoSession
	}

	s, ok := sessions[cookie.Value]
	if !ok {
		return nil, ErrNoSession
	}
	if time.Now().After(s.ExpiresAt) {
		delete(sessions, cookie.Value)
		return nil, ErrNoSession
	}

	return &s.SessionUser, nil
}

// Logout deletes the session and clears the cookie.
func Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("session_token"); err == nil {
		delete(sessions, cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:    "session_token",
		Value:   "",
		Expires: time.Unix(0, 0),
		Path:    "/",
	})
}

// RequireAuth wraps a handler so only logged-in users can reach it.
func RequireAuth(next func(w http.ResponseWriter, r *http.Request, user *SessionUser)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := GetUserFromSession(r)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r, user)
	}
}
