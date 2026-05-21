package crypto_test

import (
	"testing"

	"intern-flow/internal/crypto"
	"golang.org/x/crypto/bcrypt"
)

func TestGenerateSecureToken(t *testing.T) {
	t.Run("Default length restriction", func(t *testing.T) {
		token, err := crypto.GenerateSecureToken(10)
		if err != nil {
			t.Fatalf("Failed generating secure token: %v", err)
		}
		if len(token) != crypto.MinSecureTokenLength {
			t.Errorf("Failed validation: expected length %d, got %d", crypto.MinSecureTokenLength, len(token))
		}
	})

	t.Run("Custom valid length", func(t *testing.T) {
		requestedLength := 64
		token, err := crypto.GenerateSecureToken(requestedLength)
		if err != nil {
			t.Fatalf("Failed generating secure token: %v", err)
		}
		if len(token) != requestedLength {
			t.Errorf("Failed validation: expected length %d, got %d", requestedLength, len(token))
		}
	})
}

func TestGenerateUniqueID(t *testing.T) {
	id1, err := crypto.GenerateUniqueID()
	if err != nil {
		t.Fatalf("Failed generating unique ID 1: %v", err)
	}

	id2, err := crypto.GenerateUniqueID()
	if err != nil {
		t.Fatalf("Failed generating unique ID 2: %v", err)
	}

	if id1 == id2 {
		t.Errorf("Failed uniqueness check: ID 1 and ID 2 are identical (%d)", id1)
	}

	if id1 <= 0 || id2 <= 0 {
		t.Errorf("Failed bounds check: IDs must be strictly positive, got %d and %d", id1, id2)
	}
}

func TestPasswordHashing(t *testing.T) {
	password := "Secret123"

	hash, err := crypto.HashPassword(password, bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("Failed hashing password: %v", err)
	}

	if hash == password {
		t.Error("Failed security check: hash matches plain text password")
	}

	if !crypto.CheckPasswordHash(password, hash) {
		t.Error("Failed password verification with valid password")
	}

	if crypto.CheckPasswordHash("WrongPassword123", hash) {
		t.Error("Failed security check: system accepted invalid password")
	}
}

