package auth

import (
	"testing"
)

func TestHashPassword(t *testing.T) {
	password := "testpassword"
	hash, err := HashPassword(password)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if hash == "" {
		t.Fatal("Expected a non-empty hash")
	}

	// Test hashing the same password again should yield a different hash
	hash2, err := HashPassword(password)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if hash == hash2 {
		t.Fatal("Expected a different hash for the same password")
	}
}

func TestCheckPasswordHash(t *testing.T) {
	password := "testpassword"
	hash, err := HashPassword(password)

	if err != nil {
		t.Fatalf("Initial HashPassword failed with error: %v", err)
	}

	// Test valid password
	match, err := CheckPasswordHash(password, hash)
	if err != nil || !match {
		t.Fatalf("Expected match to be true, got %v. Error: %v", match, err)
	}

	// Test invalid password
	invalidPassword := "wrongpassword"
	match, err = CheckPasswordHash(invalidPassword, hash)
	if err != nil || match {
		t.Fatalf("Expected match to be false, got %v. Error: %v", match, err)
	}
}
