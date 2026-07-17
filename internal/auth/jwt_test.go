package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestJWTManager(t *testing.T) {
	secret := "my-secret-key-1234567890-test-key-long"
	accessExpiry := 10 * time.Minute
	refreshExpiry := 1 * time.Hour

	manager := NewJWTManager(secret, accessExpiry, refreshExpiry)
	userID := uuid.New()
	username := "testuser"

	// 1. Generate Token Pair
	pair, err := manager.GenerateTokenPair(userID, username)
	if err != nil {
		t.Fatalf("Failed to generate token pair: %v", err)
	}

	if pair.AccessToken == "" {
		t.Error("Expected access token to be non-empty")
	}
	if pair.RefreshToken == "" {
		t.Error("Expected refresh token to be non-empty")
	}

	// 2. Validate Access Token
	claims, err := manager.ValidateToken(pair.AccessToken, AccessToken)
	if err != nil {
		t.Fatalf("Failed to validate access token: %v", err)
	}

	if claims.UserID != userID {
		t.Errorf("Expected user ID %s, got %s", userID, claims.UserID)
	}
	if claims.Username != username {
		t.Errorf("Expected username %s, got %s", username, claims.Username)
	}

	// 3. Validate Refresh Token
	refreshClaims, err := manager.ValidateToken(pair.RefreshToken, RefreshToken)
	if err != nil {
		t.Fatalf("Failed to validate refresh token: %v", err)
	}

	if refreshClaims.UserID != userID {
		t.Errorf("Expected user ID %s, got %s", userID, refreshClaims.UserID)
	}

	// 4. Validate with wrong token type
	_, err = manager.ValidateToken(pair.AccessToken, RefreshToken)
	if err == nil {
		t.Error("Expected error validating access token as refresh token")
	}
}

func TestPasswordHashing(t *testing.T) {
	password := "super-secure-password"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	if hash == password {
		t.Error("Expected hash to be different from original password")
	}

	if !CheckPassword(password, hash) {
		t.Error("Expected password verification to succeed")
	}

	if CheckPassword("wrong-password", hash) {
		t.Error("Expected password verification to fail for incorrect password")
	}
}
