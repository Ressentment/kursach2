package main

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"time"
)

type Session struct {
	UserID   int
	Username string
	Role     string
	Expires  time.Time
}

var sessions = make(map[string]*Session)

func hashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}

func generateSessionID(userID int) string {
	data := time.Now().String() + string(rune(userID))
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])[:32]
}

func createSession(userID int, username, role string) string {
	sessionID := generateSessionID(userID)
	sessions[sessionID] = &Session{
		UserID:   userID,
		Username: username,
		Role:     role,
		Expires:  time.Now().Add(24 * time.Hour),
	}
	return sessionID
}

func getSession(r *http.Request) *Session {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return nil
	}
	
	session, exists := sessions[cookie.Value]
	if !exists || session.Expires.Before(time.Now()) {
		if exists {
			delete(sessions, cookie.Value)
		}
		return nil
	}
	
	return session
}

func requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session := getSession(r)
		if session == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}

func requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session := getSession(r)
		if session == nil || session.Role != "admin" {
			http.Error(w, "Access denied", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}