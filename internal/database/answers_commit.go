package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"intern-flow/internal/models"
)

const (
	getTaskStatusQuery string = `
		SELECT status 
		FROM answers 
		WHERE user_id = $1 AND task_id = $2 AND course_id = $3;
	`

	saveAnswerQuery string = `
		INSERT INTO answers (user_id, task_id, course_id, status, is_correct, got_answer, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW())
		ON CONFLICT (user_id, task_id, course_id) 
		DO UPDATE SET 
			status = EXCLUDED.status,
			is_correct = EXCLUDED.is_correct,
			got_answer = EXCLUDED.got_answer,
			updated_at = NOW();
	`

	saveHistoryQuery string = `
		INSERT INTO answer_history (user_id, task_id, course_id, author_id, status, is_correct, got_answer, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW());
	`
)

func (s *Storage) GetTaskStatus(ctx context.Context, userID, taskID, courseID int64) (models.AnswerStatus, error) {
	var status models.AnswerStatus
	err := s.db.QueryRowContext(ctx, getTaskStatusQuery, userID, taskID, courseID).Scan(&status)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.AnsStatusNotStarted, nil
		}
		return "", models.ErrScanObject.Wrap(err)
	}

	return status, nil
}

func (s *Storage) SaveAnswer(ctx context.Context, userID, taskID, courseID int64, status models.AnswerStatus,
	isCorrect models.CorrectAnsStatus, userAnswer interface{}) error {

	answerBytes, err := json.Marshal(userAnswer)
	if err != nil {
		return models.ErrFailedMarshal.Wrap(err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.ErrStartTransaction.Wrap(err)
	}

	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, saveAnswerQuery, userID, taskID, courseID, status, isCorrect, answerBytes)
	if err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}

	_, err = tx.ExecContext(ctx, saveHistoryQuery, userID, taskID, courseID, userID, status, isCorrect, answerBytes)
	if err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}

	if err := tx.Commit(); err != nil {
		return models.ErrCommitTransaction.Wrap(err)
	}

	return nil
}
