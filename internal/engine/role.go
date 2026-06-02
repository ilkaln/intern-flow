package engine

import (
	"context"
	"intern-flow/internal/models"
)

const adminKey string = "561943728"

func (e *Engine) SetAdmin(ctx context.Context, key string, userID int64) error {

	if key != adminKey {
		return models.ErrAccessDenied
	}

	if err := e.store.SetAdmin(ctx, userID); err != nil {
		return models.ErrDBSetAdmin.Wrap(err)
	}

	return nil
}
