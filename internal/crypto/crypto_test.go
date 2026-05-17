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

func TestValidateNameOrSurname(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"Valid simple name", "Ilya", true},
		{"Valid double name", "Ilya-Ivan", true},
		{"Invalid empty string", "", false},
		{"Invalid with spaces", "Ilya Ant", false},
		{"Invalid with digits", "Ilya123", false},
		{"Invalid Cyrillic", "Илья", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := crypto.ValidateNameOrSurname(tt.input); got != tt.want {
				t.Errorf("Failed validating name %q: got %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestValidateUsername(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"Valid simple username", "ilya_99", true},
		{"Valid uppercase", "ADMIN", true},
		{"Invalid empty", "", false},
		{"Invalid with space", "ilya 99", false},
		{"Invalid with hyphen", "ilya-99", false},
		{"Invalid special characters", "user!", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := crypto.ValidateUsername(tt.input); got != tt.want {
				t.Errorf("Failed validating username %q: got %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"Valid corporate email", "ioantyshev@edu.hse.ru", true},
		{"Valid standard email", "test@gmail.com", true},
		{"Invalid empty", "", false},
		{"Invalid missing @", "gmail.com", false},
		{"Invalid missing domain", "test@", false},
		{"Invalid double @", "test@@gmail.com", false},
		{"Invalid spaces", "test @gmail.com", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := crypto.ValidateEmail(tt.input); got != tt.want {
				t.Errorf("Failed validating email %q: got %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"Valid password 1", "Ab12", true},
		{"Valid password 2", "Password12345678", true},
		{"Invalid too short", "Ab1", false},
		{"Invalid too long", "Ab123456789012345", false},
		{"Invalid no digits", "Password", false},
		{"Invalid no uppercase", "password123", false},
		{"Invalid no lowercase", "PASSWORD123", false},
		{"Invalid forbidden symbols", "Pass123!", false},
		{"Invalid spaces", "Pass 123", false},
		{"Invalid Cyrillic", "Пароль1", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := crypto.ValidatePassword(tt.input); got != tt.want {
				t.Errorf("Failed validating password %q: got %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
