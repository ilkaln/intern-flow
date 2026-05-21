package engine

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"intern-flow/internal/crypto"
	"intern-flow/internal/models"
)

var (
	ErrInvalidInput    = errors.New("invalid input data")
	ErrUserExists      = errors.New("user with this username or email already exists")
	ErrInvalidAdminKey = errors.New("invalid admin registration key")
	ErrInvalidAuth     = errors.New("invalid username or password")
)

func (e *Engine) Register(ctx context.Context, user *models.User, rawPassword string) error {
	if err := ValidateUserFields(user, rawPassword); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}

	if users, err := e.store.GetUsersByUsername(ctx, user.Username); err != nil {
		return fmt.Errorf("Failed getting users with the same username: %w", err)
	} else if len(users) > 0 {
		return fmt.Errorf("Found users with the same username")
	}

	if users, err := e.store.GetUsersByEmail(ctx, user.Email); err != nil {
		return fmt.Errorf("Failed getting users with the same email: %w", err)
	} else if len(users) > 0 {
		return fmt.Errorf("Found users with the same email")
	}

	hash, err := crypto.HashPassword(rawPassword, crypto.DefaultHashCost)
	if err != nil {
		return fmt.Errorf("Failed securing password by hash: %w", err)
	}
	user.PasswordHash = hash

	if err = e.store.AddUser(ctx, user); err != nil {
		return fmt.Errorf("User did not add: %w", err)
	}

	return nil
}

func (e *Engine) Login(ctx context.Context, identifier, rawPassword string) (*models.User, string, error) {
	identifier = strings.TrimSpace(identifier)
	if identifier == "" {
		return nil, "", fmt.Errorf("Geting empty identifier")
	} else if rawPassword == "" {
		return nil, "", fmt.Errorf("Geting empty password")
	}

	usersByUsername, err := e.store.GetUsersByUsername(ctx, identifier)
	if err != nil {
		return nil, "", fmt.Errorf("Failed getting users with the same username: %w", err)
	}
	usersByEmail, err := e.store.GetUsersByEmail(ctx, identifier)
	if err != nil {
		return nil, "", fmt.Errorf("Failed getting users with the same email: %w", err)
	}

	foundUsers := append(usersByUsername, usersByEmail...)
	if len(foundUsers) < 1 {
		return nil, "", fmt.Errorf("Geting identifier not found")
	} else if len(foundUsers) > 1 {
		log.Printf("[CRITICAL] DATA CORRUPTION: found %d users for identifier '%s'", len(foundUsers), identifier)
		return nil, "", fmt.Errorf("Found more than one user by identifier")
	}

	user := foundUsers[0]

	if ok, err := crypto.ComparePasswordAndHash(rawPassword, user.PasswordHash); err != nil {
		return nil, "", fmt.Errorf("Falid comparing password")
	} else if !ok {
		return nil, "", fmt.Errorf("Invalid password")
	}

	token, err := crypto.GenerateSecureToken(crypto.MinSecureTokenLength)
	if err != nil {
		return nil, "", fmt.Errorf("Failed generation session token: %w", err)
	}

	e.sessionRWMutex.Lock()
	e.sessions[token] = Session{
		userID: user.UserID,
		timeLastRequest: time.Now(),
	}
	e.sessionRWMutex.Unlock()

	return &user, token, nil
}
