package jwt

import (
	"testing"
	"time"
)

func TestGenerateAndParseToken(t *testing.T) {
	// Initialize JWT config
	Init(&Config{
		Secret:     "test-secret-key",
		ExpireHour: 24,
	})

	userID := uint64(1)
	username := "testuser"
	name := "Test User"

	// Generate token
	token, expiresAt, err := GenerateToken(userID, username, name)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	// Token should not be empty
	if token == "" {
		t.Error("Token should not be empty")
	}

	// ExpiresAt should be in the future
	if expiresAt <= time.Now().Unix() {
		t.Error("ExpiresAt should be in the future")
	}

	// Parse token
	claims, err := ParseToken(token)
	if err != nil {
		t.Fatalf("ParseToken failed: %v", err)
	}

	// Verify claims
	if claims.UserID != userID {
		t.Errorf("UserID mismatch: expected %d, got %d", userID, claims.UserID)
	}
	if claims.Username != username {
		t.Errorf("Username mismatch: expected %s, got %s", username, claims.Username)
	}
	if claims.Name != name {
		t.Errorf("Name mismatch: expected %s, got %s", name, claims.Name)
	}
}

func TestParseInvalidToken(t *testing.T) {
	// Initialize JWT config
	Init(&Config{
		Secret:     "test-secret-key",
		ExpireHour: 24,
	})

	// Test with invalid token
	_, err := ParseToken("invalid-token")
	if err == nil {
		t.Error("ParseToken should fail for invalid token")
	}
}

func TestParseTokenWithWrongSecret(t *testing.T) {
	// Initialize JWT config with one secret
	Init(&Config{
		Secret:     "secret-1",
		ExpireHour: 24,
	})

	// Generate token
	token, _, err := GenerateToken(1, "testuser", "Test User")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	// Change secret
	Init(&Config{
		Secret:     "secret-2",
		ExpireHour: 24,
	})

	// Parse token should fail
	_, err = ParseToken(token)
	if err == nil {
		t.Error("ParseToken should fail with wrong secret")
	}
}
