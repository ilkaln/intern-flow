package database

import (
	"context"
	"fmt"
)

const (
	setAdminQuery string = `
		INSERT INTO admins (user_id) 
		VALUES ($1);
	`

	removeAdminQuery string = `
		DELETE FROM admins
		WHERE user_id = $1;
	`

	isAdminQuery string = `
		SELECT EXISTS(
			SELECT 1 
			FROM admins 
			WHERE user_id = $1
		);
	`

	updateUserRoleQuery string = `
		INSERT INTO course_users_role (course_id, user_id, user_role)
		VALUES ($1, $2, $3)
		ON CONFLICT (course_id, user_id) 
		DO UPDATE SET user_role = EXCLUDED.user_role;
	`
)

func (s *Storage) SetAdmin(ctx context.Context, userID int64) error {
	if _, err := s.db.ExecContext(ctx, setAdminQuery, userID); err != nil {
		return fmt.Errorf("Failed request to database: %w", err)
	}
	return nil
}

func (s *Storage) RemoveAdmin(ctx context.Context, userID int64) error {
	if _, err := s.db.ExecContext(ctx, removeAdminQuery, userID); err != nil {
		return fmt.Errorf("Failed request to database: %w", err)
	}
	return nil
}

func (s *Storage) IsAdmin(ctx context.Context, userID int64) (bool, error) {
	var exists bool
	
	if err := s.db.QueryRowContext(ctx, isAdminQuery, userID).Scan(&exists); err != nil {
		return false, fmt.Errorf("Failed request to database: %w", err)
	}
	
	return exists, nil
}
