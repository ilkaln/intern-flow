package engine

import (
	"context"
	"intern-flow/internal/models"
)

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
	if err := e.IsEnrollAsMentorSpectatorAdmin(ctx, userID, courseID); err != nil {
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

	if err := e.IsEnrollAsMentorSpectatorAdmin(ctx, userID, courseID); err != nil {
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

func (e *Engine) IsEnrollAsMentorSpectatorAdmin(ctx context.Context, userID, courseID int64) error {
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

func (e *Engine) GetCourseUsersByRole(ctx context.Context, token string, courseID int64, role models.RoleType) ([]models.User, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if err := e.IsEnrollAsMentorSpectatorAdmin(ctx, userID, courseID); err != nil {
		return nil, err
	}

	users, err := e.store.GetCourseUsersByRole(ctx, courseID, role)
	if err != nil {
		return nil, models.ErrGetCourseUsersByRole.Wrap(err)
	}

	return users, nil
}