package engine

import (
	"context"
	"log"
	"strings"
	"time"

	"intern-flow/internal/crypto"
	"intern-flow/internal/models"
)

func (e *Engine) ValidateSession(token string) (int64, error) {
	e.sessionRWMutex.RLock()
	session, exists := e.sessions[token]
	e.sessionRWMutex.RUnlock()

	if !exists {
		return 0, models.ErrUnauthorized
	}

	now := time.Now()
	if now.Sub(session.timeLastRequest) > sessionTTL {
		return 0, models.ErrUnauthorized
	}

	if now.Sub(session.timeLastRequest) > MinTimeDurationToUpdateLastReqTime {
		e.sessionRWMutex.Lock()
		if s, ok := e.sessions[token]; ok {
			s.timeLastRequest = now
			e.sessions[token] = s
		}
		e.sessionRWMutex.Unlock()
	}

	return session.userID, nil
}

func (e *Engine) Register(ctx context.Context, user *models.User, rawPassword string) error {
	if err := ValidateUserFields(user, rawPassword); err != nil {
		return models.ErrInvalidInputData.Wrap(err)
	}

	if users, err := e.store.GetUsersByUsername(ctx, user.Username); err != nil {
		return models.ErrDBGetUserByUsername.Wrap(err)
	} else if len(users) > 0 {
		return models.ErrUserDuplicateUsername
	}

	if users, err := e.store.GetUsersByEmail(ctx, user.Email); err != nil {
		return models.ErrDBGetUserByEmail.Wrap(err)
	} else if len(users) > 0 {
		return models.ErrUserDuplicateEmail
	}

	userID, err := crypto.GenerateUniqueID()
	if err != nil {
		return models.ErrGenerationID.Wrap(err)
	}

	hash, err := crypto.HashPassword(rawPassword, crypto.DefaultHashCost)
	if err != nil {
		return models.ErrHashPassword.Wrap(err)
	}

	user.UserID = userID
	user.PasswordHash = hash
	user.RegTime = time.Now()

	if err = e.store.AddUser(ctx, user); err != nil {
		return models.ErrDBAddUser.Wrap(err)
	}

	return nil
}

func (e *Engine) Login(ctx context.Context, identifier, rawPassword string) (string, error) {
	identifier = strings.TrimSpace(identifier)
	if identifier == "" {
		return "", models.ErrEmptyIdentifier
	} else if rawPassword == "" {
		return "", models.ErrEmptyPassword
	}

	usersByUsername, err := e.store.GetUsersByUsername(ctx, identifier)
	if err != nil {
		return "", models.ErrDBGetUserByUsername.Wrap(err)
	}
	usersByEmail, err := e.store.GetUsersByEmail(ctx, identifier)
	if err != nil {
		return "", models.ErrDBGetUserByEmail.Wrap(err)
	}

	foundUsers := append(usersByUsername, usersByEmail...)
	if len(foundUsers) < 1 {
		return "", models.ErrIdentifierNotExists
	} else if len(foundUsers) > 1 {
		log.Printf("[CRITICAL] DATA CORRUPTION: found %d users for identifier '%s'", len(foundUsers), identifier)
		return "", models.ErrDuplicateUser
	}

	user := foundUsers[0]

	if ok, err := crypto.ComparePasswordAndHash(rawPassword, user.PasswordHash); err != nil {
		return "", models.ErrComparePassword.Wrap(err)
	} else if !ok {
		return "", models.ErrWrongPassword
	}

	token, err := crypto.GenerateSecureToken(crypto.MinSecureTokenLength)
	if err != nil {
		return "", models.ErrGenerateSecureToken.Wrap(err)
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
		return 0, models.ErrInactiveSession.Wrap(err)
	}

	return userID, nil
}

func (e *Engine) GetUserProfile(ctx context.Context, token string, userID int64) (*models.User, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	user, err := e.store.GetUserByID(ctx, userID)
	if err != nil {
		return nil, models.ErrDBGetUserByID.Wrap(err)
	}

	return user, nil
}

func (e *Engine) UpdateUserProfile(ctx context.Context, token string, new_user *models.User) error {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	user, err := e.store.GetUserByID(ctx, userID)
	if err != nil {
		return models.ErrDBGetUserByID.Wrap(err)
	}

	if err := ValidateUserFieldsWithoutPassword(user); err != nil {
		return models.ErrInvalidInputData.Wrap(err)
	}

	if new_user.Username != user.Username {
		if users, err := e.store.GetUsersByUsername(ctx, new_user.Username); err != nil {
			return models.ErrDBGetUserByUsername.Wrap(err)
		} else if len(users) > 0 {
			return models.ErrUserDuplicateUsername
		}
	}

	if new_user.Email != user.Email {
		if users, err := e.store.GetUsersByEmail(ctx, new_user.Email); err != nil {
			return models.ErrDBGetUserByEmail.Wrap(err)
		} else if len(users) > 0 {
			return models.ErrUserDuplicateEmail
		}
	}

	new_user.UserID = user.UserID
	new_user.PasswordHash = user.PasswordHash
	new_user.RegTime = user.RegTime

	if err := e.store.UpdateUser(ctx, new_user); err != nil {
		return models.ErrDBUpdateUserProfile.Wrap(err)
	}

	return nil
}

func (e *Engine) UpdateUserPassword(ctx context.Context, token string, password, new_password string) error {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	user, err := e.store.GetUserByID(ctx, userID)
	if err != nil {
		return models.ErrDBGetUserByID.Wrap(err)
	}

	if ok, err := crypto.ComparePasswordAndHash(password, user.PasswordHash); err != nil {
		return models.ErrComparePassword.Wrap(err)
	} else if !ok {
		return models.ErrWrongPassword
	}

	if err := ValidateUserPassword(new_password); err != nil {
		return models.ErrInvalidInputData.Wrap(err)
	}

	hash, err := crypto.HashPassword(new_password, crypto.DefaultHashCost)
	if err != nil {
		return models.ErrHashPassword.Wrap(err)
	}

	user.PasswordHash = hash

	if err := e.store.UpdateUser(ctx, user); err != nil {
		return models.ErrDBUpdateUserPassword.Wrap(err)
	}

	return nil
}

func (e *Engine) DeleteUser(ctx context.Context, token string, password string) error {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	user, err := e.store.GetUserByID(ctx, userID)
	if err != nil {
		return models.ErrDBGetUserByID.Wrap(err)
	}

	if ok, err := crypto.ComparePasswordAndHash(password, user.PasswordHash); err != nil {
		return models.ErrComparePassword.Wrap(err)
	} else if !ok {
		return models.ErrWrongPassword
	}

	if err := e.store.DeleteUser(ctx, userID); err != nil {
		return models.ErrDBDeleteUser.Wrap(err)
	}

	return nil
}
