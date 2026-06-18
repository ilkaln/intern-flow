package database

import (
	"context"
	"database/sql"
	"errors"
	"intern-flow/internal/models"

	"github.com/jackc/pgx/v5/pgconn"
)

const (
	addInviteCodeQuery string = `
		INSERT INTO invite_codes (code, creator_id, course_id, target_role, expires_at, activations_left)
		VALUES ($1, $2, $3, $4, $5, $6);
	`

	deleteInviteCodeQuery string = `
		DELETE FROM invite_codes 
		WHERE code = $1;
	`

	getInviteCodesByCodeQuery string = `
		SELECT code, creator_id, course_id, target_role, expires_at, activations_left
		FROM invite_codes
		WHERE code = $1;
	`

	getInviteCodesByCreatorIDQuery string = `
		SELECT code, creator_id, course_id, target_role, expires_at, activations_left
		FROM invite_codes
		WHERE creator_id = $1;
	`

	getInviteCodesByCourseIDQuery string = `
		SELECT code, creator_id, course_id, target_role, expires_at, activations_left
		FROM invite_codes
		WHERE course_id = $1;
	`

	clearUnactiveInviteCodesQuery string = `
		DELETE FROM invite_codes WHERE expires_at < NOW();
	`

	activateInviteCodeQuery string = `
		UPDATE invite_codes
		SET activations_left = activations_left - 1
		WHERE code = $1 AND expires_at > NOW() AND activations_left > 0
		RETURNING code, course_id, target_role, expires_at, activations_left;
	`

	logInviteCodeActivationQuery string = `
		INSERT INTO invite_activation_history (code, user_id) 
		VALUES ($1, $2);
	`

	isInviteCodeQuery string = `
		SELECT 1
		FROM invite_codes
		WHERE code = $1;
	`
)

func (s *Storage) ClearUnactiveInviteCodes(ctx context.Context) error {

	if _, err := s.db.ExecContext(ctx, clearUnactiveInviteCodesQuery); err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}

	return nil
}

func (s *Storage) AddInviteCode(ctx context.Context, invite *models.InviteCode) error {

	if _, err := s.db.ExecContext(ctx, addInviteCodeQuery,
		invite.Code,
		invite.CreatorID,
		invite.CourseID,
		string(invite.TargetRole),
		invite.ExpiresAt,
		invite.ActivationsLeft,
	); err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}

	return nil
}

func (s *Storage) DeleteInviteCode(ctx context.Context, code string) error {
	if _, err := s.db.ExecContext(ctx, deleteInviteCodeQuery, code); err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}
	return nil
}

func (s *Storage) GetInviteCodesByCode(ctx context.Context, code string) (*models.InviteCode, error) {
	var inviteCode models.InviteCode

	err := s.db.QueryRowContext(ctx, getInviteCodesByCodeQuery, inviteCode).Scan(
		&inviteCode.Code,
		&inviteCode.CreatorID,
		&inviteCode.CourseID,
		&inviteCode.TargetRole,
		&inviteCode.ExpiresAt,
		&inviteCode.ActivationsLeft,
	)
	if err != nil {
		return nil, models.ErrDatabaseRequest.Wrap(err)
	}

	return &inviteCode, nil
}

func (s *Storage) GetInviteCodesByCreatorID(ctx context.Context, creator_id int64) ([]models.InviteCode, error) {

	rows, err := s.db.QueryContext(ctx, getInviteCodesByCreatorIDQuery, creator_id)
	if err != nil {
		return nil, models.ErrDatabaseRequest.Wrap(err)
	}
	defer rows.Close()

	var inviteCodes []models.InviteCode

	for rows.Next() {
		var c models.InviteCode
		if err := rows.Scan(
			&c.Code,
			&c.CreatorID,
			&c.CourseID,
			&c.TargetRole,
			&c.ExpiresAt,
			&c.ActivationsLeft,
		); err != nil {
			return nil, models.ErrScanObject.Wrap(err)
		}
		inviteCodes = append(inviteCodes, c)
	}

	if err = rows.Err(); err != nil {
		return nil, models.ErrRowsIteration.Wrap(err)
	}

	return inviteCodes, nil
}

func (s *Storage) GetInviteCodesByCourseID(ctx context.Context, course_id int64) ([]models.InviteCode, error) {

	rows, err := s.db.QueryContext(ctx, getInviteCodesByCourseIDQuery, course_id)
	if err != nil {
		return nil, models.ErrDatabaseRequest.Wrap(err)
	}
	defer rows.Close()

	var inviteCodes []models.InviteCode

	for rows.Next() {
		var c models.InviteCode
		if err := rows.Scan(
			&c.Code,
			&c.CreatorID,
			&c.CourseID,
			&c.TargetRole,
			&c.ExpiresAt,
			&c.ActivationsLeft,
		); err != nil {
			return nil, models.ErrScanObject.Wrap(err)
		}
		inviteCodes = append(inviteCodes, c)
	}

	if err = rows.Err(); err != nil {
		return nil, models.ErrRowsIteration.Wrap(err)
	}

	return inviteCodes, nil
}

func (s *Storage) IsInviteCode(ctx context.Context, code string) (bool, error) {
	var exists bool

	if err := s.db.QueryRowContext(ctx, isInviteCodeQuery, code).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, models.ErrScanObject.Wrap(err)
	}

	return exists, nil
}

// USE

func (s *Storage) logInviteCodeActivation(ctx context.Context, tx *sql.Tx, userID int64, code string) error {
	if _, err := tx.ExecContext(ctx, logInviteCodeActivationQuery, code, userID); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return models.ErrAlreadyActivated
		}
		return models.ErrDatabaseRequest.Wrap(err)
	}
	return nil
}

func (s *Storage) isUserNotOnCourseByRoleTX(ctx context.Context, tx *sql.Tx, userID, courseID int64, role models.RoleType) error {
	var exists bool

	if err := tx.QueryRowContext(ctx, isUserOnCourseQuery, courseID, userID, role).Scan(&exists); err != nil {
		return models.ErrScanObject.Wrap(err)
	} else if !exists {
		return models.ErrUserAlreadyEnrolled
	}

	return nil
}

func (s *Storage) activateInviteCode(ctx context.Context, tx *sql.Tx, code string, invite *models.InviteCode) error {
	err := tx.QueryRowContext(ctx, activateInviteCodeQuery, code).Scan(
		&invite.Code,
		&invite.CourseID,
		&invite.TargetRole,
		&invite.ExpiresAt,
		&invite.ActivationsLeft,
	)
	if err != nil {
		return models.ErrScanObject.Wrap(err)
	}
	return nil
}

func (s *Storage) updateUserRoleCourse(ctx context.Context, tx *sql.Tx, userID int64, role *models.UserRole) error {
	if _, err := tx.ExecContext(ctx, updateUserRoleCourseQuery, role.CourseID, userID, role.Role); err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}
	return nil
}

func (s *Storage) deleteInviteTXCode(ctx context.Context, tx *sql.Tx, code string) error {
	if _, err := tx.ExecContext(ctx, deleteInviteCodeQuery, code); err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}
	return nil
}

func (s *Storage) UseInviteCode(ctx context.Context, userID int64, code string) (*models.InviteCode, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, models.ErrStartTransaction.Wrap(err)
	}

	defer tx.Rollback()

	if err := s.logInviteCodeActivation(ctx, tx, userID, code); err != nil {
		return nil, models.ErrLogInviteActivation.Wrap(err)
	}

	var invite models.InviteCode

	if err := s.activateInviteCode(ctx, tx, code, &invite); err != nil {
		return nil, err
	}

	role := models.UserRole{CourseID: invite.CourseID, Role: invite.TargetRole}
	if err := s.updateUserRoleCourse(ctx, tx, userID, &role); err != nil {
		return nil, models.ErrUpdateRole.Wrap(err)
	}

	if err := s.isUserNotOnCourseByRoleTX(ctx, tx, userID, invite.CourseID, invite.TargetRole); err != nil {
		return nil, err
	}

	if invite.ActivationsLeft == 0 {
		if err := s.deleteInviteTXCode(ctx, tx, code); err != nil {
			return nil, models.ErrDeleteInvite.Wrap(err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, models.ErrCommitTransaction.Wrap(err)
	}

	return &invite, nil
}
