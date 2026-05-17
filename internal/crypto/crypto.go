package crypto

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"regexp"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	MinPasswordLength    = 4
	MaxPasswordLength    = 16
	MinSecureTokenLength = 32
	IDModulTime          = 1e12
	IDRandomMax          = 1e5
)

var (
	nameRegex     = regexp.MustCompile(`^[a-zA-Z-]+$`)
	usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)
	emailRegex    = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
)

// GENERATORS

func GenerateSecureToken(length int) (string, error) {

	bytesCount := max(length, MinSecureTokenLength) / 2
	bytes := make([]byte, bytesCount)

	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("Failed reading random bytes: %w", err)
	}
	return hex.EncodeToString(bytes), nil
}

func GenerateUniqueID() (int64, error) {

	now := time.Now().UnixNano()

	maxRandom := big.NewInt(IDRandomMax)
	randomNum, err := rand.Int(rand.Reader, maxRandom)
	if err != nil {
		return 0, fmt.Errorf("Failed generation random ID tail: %w", err)
	}

	uniqueID := (now%IDModulTime)*IDRandomMax + randomNum.Int64()
	return uniqueID, nil
}

func HashPassword(password string, cost int) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), max(bcrypt.DefaultCost, cost))
	if err != nil {
		return "", fmt.Errorf("Failed password hashing: %w", err)
	}
	return string(bytes), nil
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// CHECKERS

func ValidateNameOrSurname(str string) bool {
	if len(str) == 0 {
		return false
	}
	return nameRegex.MatchString(str)
}

func ValidateUsername(username string) bool {
	if len(username) == 0 {
		return false
	}
	return usernameRegex.MatchString(username)
}

func ValidateEmail(email string) bool {
	if len(email) == 0 {
		return false
	}
	return emailRegex.MatchString(email)
}

func ValidatePassword(password string) bool {
	length := len(password)
	if length < MinPasswordLength || length > MaxPasswordLength {
		return false
	}

	var hasLower, hasUpper, hasDigit bool

	for _, ch := range password {
		switch {
		case ch >= 'a' && ch <= 'z':
			hasLower = true
		case ch >= 'A' && ch <= 'Z':
			hasUpper = true
		case ch >= '0' && ch <= '9':
			hasDigit = true
		default:
			return false
		}
	}

	return hasLower && hasUpper && hasDigit
}
