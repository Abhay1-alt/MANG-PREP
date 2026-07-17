// Package middleware provides HTTP middleware for the Mango Prep API server.
package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/mango-prep/mango-prep/internal/auth"
)

type contextKey string

const UserIDKey contextKey = "user_id"
const UsernameKey contextKey = "username"

// Auth returns middleware that validates JWT access tokens.
func Auth(jwtManager *auth.JWTManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var tokenStr string
			header := r.Header.Get("Authorization")
			if header != "" {
				parts := strings.SplitN(header, " ", 2)
				if len(parts) == 2 && strings.EqualFold(parts[0], "bearer") {
					tokenStr = parts[1]
				}
			}

			// Fallback to query parameter (often needed for WebSockets)
			if tokenStr == "" {
				tokenStr = r.URL.Query().Get("token")
			}

			// Fallback to Sec-WebSocket-Protocol header
			if tokenStr == "" {
				protocols := r.Header.Get("Sec-WebSocket-Protocol")
				if protocols != "" {
					parts := strings.Split(protocols, ",")
					for _, p := range parts {
						p = strings.TrimSpace(p)
						if strings.HasPrefix(p, "bearer.") {
							// In subprotocol, replace '.' with nothing or extract token
							tokenStr = strings.TrimPrefix(p, "bearer.")
							// Set protocol response header to match subprotocol
							w.Header().Set("Sec-WebSocket-Protocol", p)
							break
						}
					}
				}
			}

			if tokenStr == "" {
				http.Error(w, `{"error":"missing authorization token"}`, http.StatusUnauthorized)
				return
			}

			claims, err := jwtManager.ValidateToken(tokenStr, auth.AccessToken)
			if err != nil {
				http.Error(w, `{"error":"invalid or expired token"}`, http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
			ctx = context.WithValue(ctx, UsernameKey, claims.Username)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// OptionalAuth extracts user info if present but does not require it.
func OptionalAuth(jwtManager *auth.JWTManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var tokenStr string
			header := r.Header.Get("Authorization")
			if header != "" {
				parts := strings.SplitN(header, " ", 2)
				if len(parts) == 2 && strings.EqualFold(parts[0], "bearer") {
					tokenStr = parts[1]
				}
			}

			if tokenStr == "" {
				tokenStr = r.URL.Query().Get("token")
			}

			if tokenStr != "" {
				claims, err := jwtManager.ValidateToken(tokenStr, auth.AccessToken)
				if err == nil {
					ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
					ctx = context.WithValue(ctx, UsernameKey, claims.Username)
					r = r.WithContext(ctx)
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}
