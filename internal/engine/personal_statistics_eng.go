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
