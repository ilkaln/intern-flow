package engine

import (
	"context"
	"fmt"
	"intern-flow/internal/models"
)

func (e *Engine) GetInternCoursesWithProgress(ctx context.Context, token string) ([]models.InternCourseProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, fmt.Errorf("Unauthorized user: %w", err)
	}

	internCourseProgress, err := e.store.GetInternCoursesProgress(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("Failed processing of getting progress: %w", err)
	}

	return internCourseProgress, nil
}

func (e *Engine) GetMentoringCoursesWithProgress(ctx context.Context, token string) ([]models.CourseProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, fmt.Errorf("Unauthorized user: %w", err)
	}

	mentoringCourseProgress, err := e.store.GetMentoringCoursesProgress(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("Failed processing of getting progress: %w", err)
	}

	return mentoringCourseProgress, nil
}

func (e *Engine) GetSpectatingCoursesWithProgress(ctx context.Context, token string) ([]models.CourseProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, fmt.Errorf("Unauthorized user: %w", err)
	}

	spectatingCourseProgress, err := e.store.GetSpectatingCoursesProgress(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("Failed processing of getting progress: %w", err)
	}

	return spectatingCourseProgress, nil
}

func (e *Engine) GetCreatedCoursesWithProgress(ctx context.Context, token string) ([]models.CourseProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, fmt.Errorf("Unauthorized user: %w", err)
	}

	if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
		return nil, fmt.Errorf("Faled role checking: %w", err)
	} else if !ok {
		return nil, ErrAccessDenied
	}

	createdCourseProgress, err := e.store.GetCreatedCoursesProgress(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("Failed processing of getting progress: %w", err)
	}

	return createdCourseProgress, nil
}

func (e *Engine) GetInternCourseTracksWithProgress(ctx context.Context, token string, courseID int64) ([]models.TrackProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, fmt.Errorf("Unauthorized user: %w", err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, "intern"); err != nil {
		return nil, fmt.Errorf("failed checking user course role: %w", err)
	} else if !ok {
		return nil, models.ErrUserNotEnrolledAsIntern
	}

	tracksProgress, err := e.store.GetInternCourseTracksProgress(ctx, courseID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed processing of getting tracks progress: %w", err)
	}

	return tracksProgress, nil
}

func (e *Engine) GetInternTrackTasksWithProgress(ctx context.Context, token string, courseID, trackID int64) ([]models.TaskProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, fmt.Errorf("Unauthorized user: %w", err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, "intern"); err != nil {
		return nil, fmt.Errorf("failed checking user course role: %w", err)
	} else if !ok {
		return nil, models.ErrUserNotEnrolledAsIntern
	}

	tasks, err := e.store.GetInternTrackTasksProgress(ctx, courseID, trackID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed processing of getting track tasks: %w", err)
	}

	return tasks, nil
}

func (e *Engine) GetCourseTracksStatsWithProgress(ctx context.Context, token string, courseID int64) ([]models.TrackStatsProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, fmt.Errorf("Unauthorized user: %w", err)
	}

	if isMentor, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, "mentor"); err != nil {
		return nil, fmt.Errorf("failed checking mentor role: %w", err)
	} else if !isMentor {
		if isSpectator, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, "spectator"); err != nil {
			return nil, fmt.Errorf("failed checking spectator role: %w", err)
		} else if !isSpectator {
			if creatorID, err := e.store.GetCourseCreator(ctx, courseID); err != nil {
				return nil, fmt.Errorf("failed checking admin role: %w", err)
			} else if creatorID.UserID != userID {
				return nil, models.ErrUserNotEnrolledAsIntern
			}
		}
	}

	tracksStats, err := e.store.GetCourseTracksStatsProgress(ctx, courseID)
	if err != nil {
		return nil, fmt.Errorf("failed processing of getting course tracks stats: %w", err)
	}

	return tracksStats, nil
}

func (e *Engine) GetTrackTasksStatsWithProgress(ctx context.Context, token string, courseID, trackID int64) ([]models.TaskStatsProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, fmt.Errorf("Unauthorized user: %w", err)
	}

	if isMentor, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, "mentor"); err != nil {
		return nil, fmt.Errorf("failed checking mentor role: %w", err)
	} else if !isMentor {
		if isSpectator, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, "spectator"); err != nil {
			return nil, fmt.Errorf("failed checking spectator role: %w", err)
		} else if !isSpectator {
			if creatorID, err := e.store.GetCourseCreator(ctx, courseID); err != nil {
				return nil, fmt.Errorf("failed checking admin role: %w", err)
			} else if creatorID.UserID != userID {
				return nil, models.ErrUserNotEnrolledAsIntern
			}
		}
	}

	tasksStats, err := e.store.GetTrackTasksStatsProgress(ctx, courseID, trackID)
	if err != nil {
		return nil, fmt.Errorf("failed processing of getting track tasks stats: %w", err)
	}

	return tasksStats, nil
}
