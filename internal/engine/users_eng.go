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
	ErrInvalidInput error = errors.New("invalid input user data")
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

	userID, err := crypto.GenerateUniqueID()
	if err != nil {
		return fmt.Errorf("Failed generation ID: %w", err)
	}

	hash, err := crypto.HashPassword(rawPassword, crypto.DefaultHashCost)
	if err != nil {
		return fmt.Errorf("Failed securing password by hash: %w", err)
	}

	user.UserID = userID
	user.PasswordHash = hash
	user.RegTime = time.Now()

	if err = e.store.AddUser(ctx, user); err != nil {
		return fmt.Errorf("User did not add: %w", err)
	}

	return nil
}

func (e *Engine) Login(ctx context.Context, identifier, rawPassword string) (string, error) {
	identifier = strings.TrimSpace(identifier)
	if identifier == "" {
		return "", fmt.Errorf("Geting empty identifier")
	} else if rawPassword == "" {
		return "", fmt.Errorf("Geting empty password")
	}

	usersByUsername, err := e.store.GetUsersByUsername(ctx, identifier)
	if err != nil {
		return "", fmt.Errorf("Failed getting users with the same username: %w", err)
	}
	usersByEmail, err := e.store.GetUsersByEmail(ctx, identifier)
	if err != nil {
		return "", fmt.Errorf("Failed getting users with the same email: %w", err)
	}

	foundUsers := append(usersByUsername, usersByEmail...)
	if len(foundUsers) < 1 {
		return "", fmt.Errorf("Geting identifier not found")
	} else if len(foundUsers) > 1 {
		log.Printf("[CRITICAL] DATA CORRUPTION: found %d users for identifier '%s'", len(foundUsers), identifier)
		return "", fmt.Errorf("Found more than one user by identifier")
	}

	user := foundUsers[0]

	if ok, err := crypto.ComparePasswordAndHash(rawPassword, user.PasswordHash); err != nil {
		return "", fmt.Errorf("Falid comparing password")
	} else if !ok {
		return "", fmt.Errorf("Invalid password")
	}

	token, err := crypto.GenerateSecureToken(crypto.MinSecureTokenLength)
	if err != nil {
		return "", fmt.Errorf("Failed generation session token: %w", err)
	}

	e.sessionRWMutex.Lock()
	e.sessions[token] = Session{
		userID:          user.UserID,
		timeLastRequest: time.Now(),
	}
	e.sessionRWMutex.Unlock()

	return token, nil
}

func (e *Engine) GetMyUserID(ctx context.Context, token string) (int64, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return 0, fmt.Errorf("Unauthorized user: %w", err)
	}

	return userID, nil
}

func (e *Engine) GetUserProfile(ctx context.Context, token string, userID int64) (*models.User, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, fmt.Errorf("Unauthorized user: %w", err)
	}

	user, err := e.store.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed processing of getting user: %w", err)
	}

	return user, nil
}

func (e *Engine) UpdateUserProfile(ctx context.Context, token string, new_user *models.User) error {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return fmt.Errorf("Unauthorized user: %w", err)
	}

	user, err := e.store.GetUserByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("Failed getting user: %w", err)
	}

	if err := ValidateUserFieldsWithoutPassword(user); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}

	if new_user.Username != user.Username {
		if users, err := e.store.GetUsersByUsername(ctx, new_user.Username); err != nil {
			return fmt.Errorf("Failed getting users with the same username: %w", err)
		} else if len(users) > 0 {
			return fmt.Errorf("Found users with the same username")
		}
	}

	if new_user.Email != user.Email {
		if users, err := e.store.GetUsersByEmail(ctx, new_user.Email); err != nil {
			return fmt.Errorf("Failed getting users with the same email: %w", err)
		} else if len(users) > 0 {
			return fmt.Errorf("Found users with the same email")
		}
	}

	new_user.UserID = user.UserID
	new_user.PasswordHash = user.PasswordHash
	new_user.RegTime = user.RegTime

	if err := e.store.UpdateUser(ctx, new_user); err != nil {
		return nil
	}

	return nil
}

func (e *Engine) UpdateUserPassword(ctx context.Context, token string, password, new_password string) error {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return fmt.Errorf("Unauthorized user: %w", err)
	}

	user, err := e.store.GetUserByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("Failed getting user: %w", err)
	}

	if ok, err := crypto.ComparePasswordAndHash(password, user.PasswordHash); err != nil {
		return fmt.Errorf("Falid comparing password")
	} else if !ok {
		return fmt.Errorf("Invalid password")
	}

	if err := ValidateUserPassword(new_password); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}

	hash, err := crypto.HashPassword(new_password, crypto.DefaultHashCost)
	if err != nil {
		return fmt.Errorf("Failed securing password by hash: %w", err)
	}

	user.PasswordHash = hash

	if err := e.store.UpdateUser(ctx, user); err != nil {
		return nil
	}

	return nil
}

func (e *Engine) IsEnrollAsMentorSpectatorAdmin(ctx context.Context, userID, courseID int64) error {
	if isMentor, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, "mentor"); err != nil {
		return fmt.Errorf("failed checking mentor role: %w", err)
	} else if !isMentor {
		if isSpectator, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, "spectator"); err != nil {
			return fmt.Errorf("failed checking spectator role: %w", err)
		} else if !isSpectator {
			if creatorID, err := e.store.GetCourseCreator(ctx, courseID); err != nil {
				return fmt.Errorf("failed checking admin role: %w", err)
			} else if creatorID.UserID != userID {
				return models.ErrUserNotEnrolledAsIntern
			}
		}
	}
	return nil
}

func (e *Engine) GetCourseUsersByRole(ctx context.Context, token string, courseID int64, role models.RoleType) ([]models.User, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, fmt.Errorf("Unauthorized user: %w", err)
	}

	if err := e.IsEnrollAsMentorSpectatorAdmin(ctx, userID, courseID); err != nil {
		return nil, err
	}

	users, err := e.store.GetCourseUsersByRole(ctx, courseID, role)
	if err != nil {
		return nil, fmt.Errorf("failed processing of getting %s of course: %w", role, err)
	}

	return users, nil
}
