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
