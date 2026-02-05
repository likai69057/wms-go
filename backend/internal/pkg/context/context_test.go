package context

import (
	"context"
	"testing"
)

func TestWithUserID_And_GetUserID(t *testing.T) {
	ctx := context.Background()

	// Test with user ID
	ctx = WithUserID(ctx, 123)
	userID := GetUserID(ctx)

	if userID != 123 {
		t.Errorf("Expected user ID 123, got %d", userID)
	}
}

func TestGetUserID_WithoutUserID(t *testing.T) {
	ctx := context.Background()

	// Test without user ID - should return 0
	userID := GetUserID(ctx)

	if userID != 0 {
		t.Errorf("Expected user ID 0, got %d", userID)
	}
}

func TestWithUsername_And_GetUsername(t *testing.T) {
	ctx := context.Background()

	// Test with username
	ctx = WithUsername(ctx, "admin")
	username := GetUsername(ctx)

	if username != "admin" {
		t.Errorf("Expected username 'admin', got '%s'", username)
	}
}

func TestGetUsername_WithoutUsername(t *testing.T) {
	ctx := context.Background()

	// Test without username - should return empty string
	username := GetUsername(ctx)

	if username != "" {
		t.Errorf("Expected empty username, got '%s'", username)
	}
}

func TestCombinedContext(t *testing.T) {
	ctx := context.Background()

	// Add both user ID and username
	ctx = WithUserID(ctx, 456)
	ctx = WithUsername(ctx, "testuser")

	// Verify both values are retrievable
	userID := GetUserID(ctx)
	username := GetUsername(ctx)

	if userID != 456 {
		t.Errorf("Expected user ID 456, got %d", userID)
	}
	if username != "testuser" {
		t.Errorf("Expected username 'testuser', got '%s'", username)
	}
}
