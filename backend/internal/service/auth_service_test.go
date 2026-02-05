package service

import (
	"testing"
)

func TestHashPassword(t *testing.T) {
	password := "testPassword123"

	// Test password hashing
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}

	// Hash should not be empty
	if hash == "" {
		t.Error("Hash should not be empty")
	}

	// Hash should be different from original password
	if hash == password {
		t.Error("Hash should be different from original password")
	}

	// Verify password should return true for correct password
	if !VerifyPassword(password, hash) {
		t.Error("VerifyPassword should return true for correct password")
	}

	// Verify password should return false for incorrect password
	if VerifyPassword("wrongPassword", hash) {
		t.Error("VerifyPassword should return false for incorrect password")
	}
}

func TestHashPasswordDifferentHashes(t *testing.T) {
	password := "testPassword123"

	// Hash the same password twice
	hash1, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}

	hash2, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}

	// Hashes should be different due to salt
	if hash1 == hash2 {
		t.Error("Hashes should be different due to salt")
	}

	// Both hashes should verify correctly
	if !VerifyPassword(password, hash1) {
		t.Error("VerifyPassword should return true for hash1")
	}
	if !VerifyPassword(password, hash2) {
		t.Error("VerifyPassword should return true for hash2")
	}
}
