package engine

import (
	"context"
	"intern-flow/internal/models"
)

func (e *Engine) GetCreatedTasks(ctx context.Context, token string) ([]models.TaskInfo, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsRole(ctx, userID, models.RoleTypeMentor); err != nil {
		return nil, models.ErrCheckRole.Wrap(err)
	} else if !ok {
		if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
			return nil, models.ErrCheckAdmin.Wrap(err)
		} else if !ok {
			return nil, models.ErrAccessDenied
		}
	}

	tasks, err := e.store.GetCreatedTasks(ctx, userID)
	if err != nil {
		return nil, models.ErrDBGetCreatedTasks.Wrap(err)
	}

	return tasks, nil
}

func (e *Engine) GetCreatedTracks(ctx context.Context, token string) ([]models.TrackInfo, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsRole(ctx, userID, models.RoleTypeMentor); err != nil {
		return nil, models.ErrCheckRole.Wrap(err)
	} else if !ok {
		if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
			return nil, models.ErrCheckAdmin.Wrap(err)
		} else if !ok {
			return nil, models.ErrAccessDenied
		}
	}

	tracks, err := e.store.GetCreatedTracks(ctx, userID)
	if err != nil {
		return nil, models.ErrDBGetCreatedTracks.Wrap(err)
	}

	return tracks, nil
}

// FOR USER ABOUT EDU
// INTERN
func (e *Engine) GetInternCoursesWithProgress(ctx context.Context, token string) ([]models.InternCourseProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	internCourseProgress, err := e.store.GetInternCoursesProgress(ctx, userID)
	if err != nil {
		return nil, models.ErrGetInternCoursesProgress.Wrap(err)
	}

	return internCourseProgress, nil
}

func (e *Engine) GetInternCourseTracksWithProgress(ctx context.Context, token string, courseID int64) ([]models.TrackProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, "intern"); err != nil {
		return nil, models.ErrFindUserOnCourseByRole.Wrap(err)
	} else if !ok {
		return nil, models.ErrUserNotEnrolledAsIntern
	}

	tracksProgress, err := e.store.GetInternCourseTracksProgress(ctx, courseID, userID)
	if err != nil {
		return nil, models.ErrGetInternCourseTracksProgress.Wrap(err)
	}

	return tracksProgress, nil
}

func (e *Engine) GetInternTrackTasksWithProgress(ctx context.Context, token string, courseID, trackID int64) ([]models.TaskProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, "intern"); err != nil {
		return nil, models.ErrFindUserOnCourseByRole.Wrap(err)
	} else if !ok {
		return nil, models.ErrUserNotEnrolledAsIntern
	}

	tasks, err := e.store.GetInternTrackTasksProgress(ctx, courseID, trackID, userID)
	if err != nil {
		return nil, models.ErrGetInternTrackTasksProgress.Wrap(err)
	}

	return tasks, nil
}

// MENTOR

func (e *Engine) GetMentoringCoursesWithProgress(ctx context.Context, token string) ([]models.CourseProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	mentoringCourseProgress, err := e.store.GetMentoringCoursesProgress(ctx, userID)
	if err != nil {
		return nil, models.ErrGetMentorCoursesProgress.Wrap(err)
	}

	return mentoringCourseProgress, nil
}

// SPECTATOR

func (e *Engine) GetSpectatingCoursesWithProgress(ctx context.Context, token string) ([]models.CourseProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	spectatingCourseProgress, err := e.store.GetSpectatingCoursesProgress(ctx, userID)
	if err != nil {
		return nil, models.ErrGetSpectatorCoursesProgress.Wrap(err)
	}

	return spectatingCourseProgress, nil
}

// CREATOR (ADMIN)

func (e *Engine) GetCreatedCoursesWithProgress(ctx context.Context, token string) ([]models.CourseProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
		return nil, models.ErrCheckAdmin.Wrap(err)
	} else if !ok {
		return nil, models.ErrAccessDenied
	}

	createdCourseProgress, err := e.store.GetCreatedCoursesProgress(ctx, userID)
	if err != nil {
		return nil, models.ErrGetCreatedCoursesProgress.Wrap(err)
	}

	return createdCourseProgress, nil
}

// ABOUT EDU STATISTICS

func (e *Engine) GetCourseTracksStatsWithProgress(ctx context.Context, token string, courseID int64) ([]models.TrackStatsProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}
	if err := e.isEnrollAsMentorSpectatorAdmin(ctx, userID, courseID); err != nil {
		return nil, err
	}

	tracksStats, err := e.store.GetCourseTracksStatsProgress(ctx, courseID)
	if err != nil {
		return nil, models.ErrGetCourseTracksStatsProgress.Wrap(err)
	}

	return tracksStats, nil
}

func (e *Engine) GetTrackTasksStatsWithProgress(ctx context.Context, token string, courseID, trackID int64) ([]models.TaskStatsProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if err := e.isEnrollAsMentorSpectatorAdmin(ctx, userID, courseID); err != nil {
		return nil, err
	}

	tasksStats, err := e.store.GetTrackTasksStatsProgress(ctx, courseID, trackID)
	if err != nil {
		return nil, models.ErrGetTrackTasksStatsProgress.Wrap(err)
	}

	return tasksStats, nil
}

// FOR USERS ABOUT USERS
// GET USERS ON COURSE

func (e *Engine) isEnrollAsMentorSpectatorAdmin(ctx context.Context, userID, courseID int64) error {
	if isMentor, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, "mentor"); err != nil {
		return models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as mentor")
	} else if !isMentor {
		if isSpectator, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, "spectator"); err != nil {
			return models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as spectator")
		} else if !isSpectator {
			if creatorID, err := e.store.GetCourseCreator(ctx, courseID); err != nil {
				return models.ErrGetCourseCreator.Wrap(err)
			} else if creatorID.UserID != userID {
				return models.ErrUserNotEnrolledAsIntern
			}
		}
	}
	return nil
}

func (e *Engine) isActiveAdminAndCourseCreator(ctx context.Context, userID, courseID int64) error {
	if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
		return models.ErrCheckAdmin.Wrap(err)
	} else if !ok {
		return models.ErrAccessDenied
	}

	if creatorID, err := e.store.GetCourseCreator(ctx, courseID); err != nil {
		return models.ErrGetCourseCreator.Wrap(err)
	} else if creatorID.UserID != userID {
		return models.ErrAccessDenied
	}

	return nil
}

func (e *Engine) GetCourseUsersByRole(ctx context.Context, token string, courseID int64, role models.RoleType) ([]models.User, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if err := e.isEnrollAsMentorSpectatorAdmin(ctx, userID, courseID); err != nil {
		return nil, err
	}

	users, err := e.store.GetCourseUsersByRole(ctx, courseID, role)
	if err != nil {
		return nil, models.ErrGetCourseUsersByRole.Wrap(err)
	}

	return users, nil
}

// USERS ROLES ON COURSES

func (e *Engine) SetCourseRole(ctx context.Context, token string, courseID, targetUserID int64, role models.RoleType) error {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if err := e.isEnrollAsMentorSpectatorAdmin(ctx, userID, courseID); err != nil {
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

	if err := e.isActiveAdminAndCourseCreator(ctx, userID, courseID); err != nil {
		return err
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

func (e *Engine) LeaveCourseRole(ctx context.Context, token string, courseID int64, role models.RoleType) error {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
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

// ATTACH / DETACH INTERNS TO / FROM MENTOR

func (e *Engine) AttachInternsToMentor(ctx context.Context, token string, internIDs []int64, courseID, mentorID int64) error {

	reqUserID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if reqUserID != mentorID {
		if err := e.isActiveAdminAndCourseCreator(ctx, reqUserID, courseID); err != nil {
			return err
		}
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, mentorID, courseID, models.RoleTypeMentor); err != nil {
		return models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as mentor")
	} else if !ok {
		return models.ErrUserIsNotCourseMentor
	}

	if ok, err := e.store.AreAllUsersOnCourseByRole(ctx, internIDs, courseID, models.RoleTypeIntern); err != nil {
		return models.ErrCheckRole.Wrap(err)
	} else if !ok {
		return models.ErrNotInternOnCourse
	}

	if err := e.store.AttachInternsToMentor(ctx, internIDs, courseID, mentorID); err != nil {
		return models.ErrDBAttachInternsToMentor.Wrap(err)
	}
	return nil
}

func (e *Engine) AttachAllInternssToMentor(ctx context.Context, token string, courseID, mentorID int64) error {

	reqUserID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if reqUserID != mentorID {
		if err := e.isActiveAdminAndCourseCreator(ctx, reqUserID, courseID); err != nil {
			return err
		}
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, mentorID, courseID, models.RoleTypeMentor); err != nil {
		return models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as mentor")
	} else if !ok {
		return models.ErrUserIsNotCourseMentor
	}

	interns, err := e.store.GetCourseUsersByRole(ctx, courseID, models.RoleTypeIntern)
	if err != nil {
		return models.ErrGetCourseUsersByRole.Wrap(err)
	}

	var internIDs []int64
	for _, intern := range interns {
		internIDs = append(internIDs, intern.UserID)
	}

	if err := e.store.AttachInternsToMentor(ctx, internIDs, courseID, mentorID); err != nil {
		return models.ErrDBAttachInternsToMentor.Wrap(err)
	}
	return nil
}

func (e *Engine) DetachInternsFromMentor(ctx context.Context, token string, internIDs []int64, courseID, mentorID int64) error {
	reqUserID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if reqUserID != mentorID {
		if err := e.isActiveAdminAndCourseCreator(ctx, reqUserID, courseID); err != nil {
			return err
		}
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, mentorID, courseID, models.RoleTypeMentor); err != nil {
		return models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as mentor")
	} else if !ok {
		return models.ErrUserIsNotCourseMentor
	}

	if ok, err := e.store.AreAllUsersOnCourseByRole(ctx, internIDs, courseID, models.RoleTypeIntern); err != nil {
		return models.ErrCheckRole.Wrap(err)
	} else if !ok {
		return models.ErrNotInternOnCourse
	}

	if err := e.store.DetachInternssFromMentor(ctx, courseID, mentorID, internIDs); err != nil {
		return models.ErrDBDetachInternsFromMentor.Wrap(err)
	}
	return nil
}

func (e *Engine) DetachAllInternsFromMentor(ctx context.Context, token string, courseID, mentorID int64) error {

	reqUserID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if reqUserID != mentorID {
		if err := e.isActiveAdminAndCourseCreator(ctx, reqUserID, courseID); err != nil {
			return err
		}
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, mentorID, courseID, models.RoleTypeMentor); err != nil {
		return models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as mentor")
	} else if !ok {
		return models.ErrUserIsNotCourseMentor
	}

	if err := e.store.DetachAllInternsFromMentor(ctx, courseID, mentorID); err != nil {
		return models.ErrDBDetachInternsFromMentor.Wrap(err)
	}

	return nil
}

func (e *Engine) GetMentorInterns(ctx context.Context, token string, courseID int64) ([]models.MentorInternItem, error) {

	mentorID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, mentorID, courseID, models.RoleTypeMentor); err != nil {
		return nil, models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as mentor")
	} else if !ok {
		return nil, models.ErrAccessDenied
	}

	interns, err := e.store.GetMentorInterns(ctx, courseID, mentorID)
	if err != nil {
		return nil, models.ErrDBGetMentorInterns.Wrap(err)
	}

	if interns == nil {
		interns = make([]models.MentorInternItem, 0)
	}

	return interns, nil
}
