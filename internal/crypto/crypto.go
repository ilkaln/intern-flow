package crypto

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	MinPasswordLength    = 4
	MaxPasswordLength    = 16
	MinSecureTokenLength = 32
	IDModulTime          = 1e12
	IDRandomMax          = 1e5
	DefaultHashCost      = bcrypt.DefaultCost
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
		return "", fmt.Errorf("Failed hash generation: %w", err)
	}
	return string(bytes), nil
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// CHECKERS

func ComparePasswordAndHash(password, hash string) (bool, error) {

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return false, nil
		}
		return false, fmt.Errorf("Failed bcrypt comparing password and hash: %w", err)
	}

	return true, nil
}
