package database

import (
	"context"
	"fmt"
	"intern-flow/internal/crypto"
	"intern-flow/internal/models"
	"time"
)

const (
	addUserQuery string = `
		INSERT INTO users (user_id, username, password_hash, name, surname, role, email, registration_time)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8);
	`
	getUserByIDQuery string = `
		SELECT user_id, username, password_hash, name, surname, role, email, registration_time
		FROM users
		WHERE user_id = $1;
	`

	updateUserQuery string = `
		UPDATE users
		SET username = $2, password_hash = $3, name = $4, surname = $5, role = $6, email = $7
		WHERE user_id = $1;
	`

	deleteUserQuery string = `
		DELETE FROM users
		WHERE user_id = $1;
	`
)

func (s *Storage) AddUser(ctx context.Context, user *models.User) error {
	var err error

	user.UserID, err = crypto.GenerateUniqueID()
	if err != nil {
		return fmt.Errorf("Failed generation ID: %w", err)
	}

	user.RegTime = time.Now()

	_, err = s.db.ExecContext(ctx, addUserQuery, user.UserID, user.Username, user.PasswordHash, user.Name, user.Surname, user.Role, user.Email, user.RegTime)
	if err != nil {
		return fmt.Errorf("Failed request to database: %w", err)
	}

	return nil
}

func (s *Storage) GetUserByID(ctx context.Context, userID int64) (*models.User, error) {
	var user models.User

	err := s.db.QueryRowContext(ctx, getUserByIDQuery, userID).Scan(
		&user.UserID,
		&user.Username,
		&user.PasswordHash,
		&user.Name,
		&user.Surname,
		&user.Role,
		&user.Email,
		&user.RegTime,
	)

	if err != nil {
		return nil, fmt.Errorf("Failed request to database: %w", err)
	}

	return &user, nil
}

func (s *Storage) UpdateUser(ctx context.Context, user *models.User) error {
	_, err := s.db.ExecContext(
		ctx,
		updateUserQuery,
		user.UserID,
		user.Username,
		user.PasswordHash,
		user.Name,
		user.Surname,
		user.Role,
		user.Email,
	)
	if err != nil {
		return fmt.Errorf("Failed request to database: %w", err)
	}

	return nil
}

func (s *Storage) DeleteUser(ctx context.Context, userID string) error {
	_, err := s.db.ExecContext(ctx, deleteUserQuery, userID)
	if err != nil {
		return fmt.Errorf("Failed request to database: %w", err)
	}

	return nil
}
