package handler

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/mango-prep/mango-prep/internal/middleware"
)

// getUserID extracts the authenticated user ID from the request context.
func getUserID(r *http.Request) uuid.UUID {
	userID, _ := r.Context().Value(middleware.UserIDKey).(uuid.UUID)
	return userID
}

// getUsername extracts the authenticated username from the request context.
func getUsername(r *http.Request) string {
	username, _ := r.Context().Value(middleware.UsernameKey).(string)
	return username
}
