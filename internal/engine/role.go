package engine

import (
	"context"
	"intern-flow/internal/models"
)

const adminKey string = "561943728"

// DEVELOPER'S METHODS

func (e *Engine) SetAdmin(ctx context.Context, key string, userID int64) error {

	if key != adminKey {
		return models.ErrAccessDenied
	}

	if err := e.store.SetAdmin(ctx, userID); err != nil {
		return models.ErrDBSetAdmin.Wrap(err)
	}

	return nil
}

func (e *Engine) UnsetAdmin(ctx context.Context, key string, userID int64) error {

	if key != adminKey {
		return models.ErrAccessDenied
	}

	if err := e.isActiveAdmin(ctx, userID); err != nil {
		return err
	}

	if err := e.store.RemoveAdmin(ctx, userID); err != nil {
		return models.ErrDBRemoveAdmin.Wrap(err)
	}

	return nil
}

// CHANGE USERS ROLES ON COURSES

func (e *Engine) SetUserCourseRole(ctx context.Context, token string, courseID, targetUserID int64, role models.RoleType) error {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, targetUserID, courseID, role); err != nil {
		return models.ErrFindUserOnCourseByRole.Wrap(err)
	} else if ok {
		return models.ErrUserAlreadyEnrolled
	}

	if role == models.RoleTypeIntern {
		return models.ErrAccessDenied.WrapWithComment(nil, "forbidden to forcibly attach intern to course")
	}

	if err := e.isActiveAdminAndCourseCreator(ctx, userID, courseID); err != nil {
		return err
	}

	roleObject := models.UserRole{
		CourseID: courseID,
		Role:     role,
	}

	if err := e.store.SetUserCourseRole(ctx, &roleObject, targetUserID); err != nil {
		return models.ErrDBSetRoleOnCourse.Wrap(err)
	}

	return nil
}

func (e *Engine) RemoveCourseRole(ctx context.Context, token string, courseID, targetUserID int64, role models.RoleType) error {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, targetUserID, courseID, role); err != nil {
		return models.ErrFindUserOnCourseByRole.Wrap(err)
	} else if !ok {
		return models.ErrUserNotEnrolled
	}

	if role == models.RoleTypeIntern {
		if err := e.isEnrollAsMentorAdmin(ctx, userID, courseID); err != nil {
			return err
		}
	} else {
		if err := e.isActiveAdminAndCourseCreator(ctx, userID, courseID); err != nil {
			return err
		}
	}

	roleObject := models.UserRole{
		CourseID: courseID,
		Role:     role,
	}

	if err := e.store.RemoveUserCourseRole(ctx, &roleObject, targetUserID); err != nil {
		return models.ErrDBRemoveRoleFromCourse.Wrap(err)
	}

	return nil
}

func (e *Engine) BecomeCourseIntern(ctx context.Context, token string, courseID int64) error {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, models.RoleTypeIntern); err != nil {
		return models.ErrFindUserOnCourseByRole.Wrap(err)
	} else if ok {
		return models.ErrUserAlreadyEnrolled
	}

	if err := e.isEnrollAsMentorSpectatorAdmin(ctx, userID, courseID); err != nil {
		return err
	}

	roleObject := models.UserRole{
		CourseID: courseID,
		Role:     models.RoleTypeIntern,
	}

	if err := e.store.SetUserCourseRole(ctx, &roleObject, userID); err != nil {
		return models.ErrDBSetRoleOnCourse.Wrap(err)
	}

	return nil
}

func (e *Engine) LeaveCourseRole(ctx context.Context, token string, courseID int64, role models.RoleType) error {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, role); err != nil {
		return models.ErrFindUserOnCourseByRole.Wrap(err)
	} else if !ok {
		return models.ErrUserNotEnrolled
	}

	roleObject := models.UserRole{
		CourseID: courseID,
		Role:     role,
	}

	if err := e.store.RemoveUserCourseRole(ctx, &roleObject, userID); err != nil {
		return models.ErrDBRemoveRoleFromCourse.Wrap(err)
	}

	return nil
}

// GET ROLE STATUSES

func (e *Engine) GetRolesStatuses(ctx context.Context, token string) (*models.RolesStatuses, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	var roles models.RolesStatuses

	if roles.IsMentor, err = e.store.IsRole(ctx, userID, models.RoleTypeMentor); err != nil {
		return nil, models.ErrCheckRole.WrapWithComment(err, "as mentor")
	}

	if roles.IsSpectator, err = e.store.IsRole(ctx, userID, models.RoleTypeSpectator); err != nil {
		return nil, models.ErrCheckRole.WrapWithComment(err, "as spectator")
	}

	if roles.IsAdmin, err = e.store.IsAdmin(ctx, userID); err != nil {
		return nil, models.ErrCheckAdmin.Wrap(err)
	}

	return &roles, nil
}
