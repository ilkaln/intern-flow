package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"intern-flow/internal/models"
	"time"
)

const (
	// 1. Атомарное тушение задачи по таймауту (работает для конкретной тройки ключей)
	// Возвращает измененные данные, если тушение произошло, чтобы мы могли записать это в историю
	expireAnswerQuery string = `
        WITH expired AS (
            UPDATE answers
            SET 
                status = CASE WHEN $4 = 'long_ans' THEN 'under_review'::answer_status_enum ELSE 'completed'::answer_status_enum END,
                is_correct = 'wrong_answer'::is_correct_enum,
                updated_at = NOW()
            WHERE 
                user_id = $1 AND task_id = $2 AND course_id = $3
                AND status = 'in_progress'
				AND ($4 != 'long_ans' OR ($4 = 'long_ans' AND started_at = updated_at))
                AND updated_at + ($5::BIGINT / 1000 || ' microseconds')::INTERVAL < NOW()
            RETURNING user_id, task_id, course_id, status, is_correct, got_answer, updated_at
        )
        INSERT INTO answer_history (user_id, task_id, course_id, author_id, status, is_correct, got_answer, created_at)
        SELECT e.user_id, e.task_id, e.course_id, e.user_id, e.status, e.is_correct, e.got_answer, e.updated_at
        FROM expired e
        RETURNING status;
    `

	getTaskStateQuery string = `
        SELECT 
            COALESCE(a.status, 'not_started')::TEXT, 
            a.started_at, 
            a.updated_at,
            d.deadline
        FROM (SELECT $1::BIGINT AS user_id, $2::BIGINT AS task_id, $3::BIGINT AS course_id) idx
        LEFT JOIN answers a ON a.user_id = idx.user_id AND a.task_id = idx.task_id AND a.course_id = idx.course_id
        LEFT JOIN deadlines d ON d.task_id = idx.task_id AND d.course_id = idx.course_id;
    `

	// 3. Запрос для фиксации старта задачи (метод Begin)
	// Заполняет started_at только если запись создается впервые
	saveStartAnswerQuery string = `
        INSERT INTO answers (user_id, task_id, course_id, status, started_at, updated_at)
        VALUES ($1, $2, $3, 'in_progress', $4, $4)
        ON CONFLICT (user_id, task_id, course_id) 
        DO UPDATE SET 
            status = 'in_progress'::answer_status_enum, 
            is_correct = 'indefinite'::is_correct_enum, 
            got_answer = NULL, 
            updated_at = NOW();
    `

	saveHistoryQuery string = `
		INSERT INTO answer_history (user_id, task_id, course_id, author_id, status, is_correct, got_answer, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8);
	`

	saveAnswerQuery string = `
        INSERT INTO answers (user_id, task_id, course_id, status, is_correct, got_answer, started_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $7)
        ON CONFLICT (user_id, task_id, course_id) 
        DO UPDATE SET 
            status = EXCLUDED.status, 
            is_correct = EXCLUDED.is_correct, 
            got_answer = EXCLUDED.got_answer, 
            started_at = COALESCE(answers.started_at, EXCLUDED.started_at),
            updated_at = EXCLUDED.updated_at;
    `

	getLastAnswerQuery string = `
		SELECT user_id, task_id, course_id, status, is_correct, got_answer, started_at, updated_at
		FROM answers
		WHERE user_id = $1 AND task_id = $2 AND course_id = $3;
	`
)

func (s *Storage) checkAndExpire(ctx context.Context, userID, taskID, courseID int64, taskType string, limit time.Duration) error {
	_, err := s.db.ExecContext(ctx, expireAnswerQuery, userID, taskID, courseID, taskType, int64(limit))
	if err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}
	return nil
}

func (s *Storage) GetTaskState(ctx context.Context, userID, taskID, courseID int64, taskType string, limit time.Duration) (*models.TaskState, error) {
	if err := s.checkAndExpire(ctx, userID, taskID, courseID, taskType, limit); err != nil {
		return nil, err
	}

	var (
		state     models.TaskState
		updAtNull sql.NullTime
	)

	err := s.db.QueryRowContext(ctx, getTaskStateQuery, userID, taskID, courseID).Scan(&state.Status, &state.StartedAt, &updAtNull, &state.Deadline)
	if err != nil {
		return nil, models.ErrScanObject.Wrap(err)
	}

	if updAtNull.Valid {
		state.UpdatedAt = updAtNull.Time
	} else {
		state.UpdatedAt = time.Now()
	}

	return &state, nil
}

func (s *Storage) SaveBeginAnswer(ctx context.Context, userID, taskID, courseID int64) (time.Time, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return time.Time{}, models.ErrStartTransaction.Wrap(err)
	}
	defer tx.Rollback()

	now := time.Now()

	_, err = tx.ExecContext(ctx, saveStartAnswerQuery, userID, taskID, courseID, now)
	if err != nil {
		return time.Time{}, models.ErrDatabaseRequest.WrapWithComment(err, "save start")
	}

	var nullJSON []byte = nil
	_, err = tx.ExecContext(ctx, saveHistoryQuery, userID, taskID, courseID, userID,
		models.AnsStatusInProgress, models.IndefiniteAns, nullJSON, now)
	if err != nil {
		return time.Time{}, models.ErrDatabaseRequest.WrapWithComment(err, "save history")
	}

	if err := tx.Commit(); err != nil {
		return time.Time{}, models.ErrCommitTransaction.Wrap(err)
	}

	return now, nil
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

	now := time.Now()

	if _, err = tx.ExecContext(ctx, saveAnswerQuery, userID, taskID, courseID, status, isCorrect, answerBytes, now); err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}

	if _, err = tx.ExecContext(ctx, saveHistoryQuery, userID, taskID, courseID, userID, status, isCorrect, answerBytes, now); err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}

	if err := tx.Commit(); err != nil {
		return models.ErrCommitTransaction.Wrap(err)
	}

	return nil
}

func (s *Storage) GetLastAnswer(ctx context.Context, userID, taskID, courseID int64, taskType string, limit time.Duration) (*models.DBAnswer, error) {
	if err := s.checkAndExpire(ctx, userID, taskID, courseID, taskType, limit); err != nil {
		return nil, err
	}
	var ans models.DBAnswer

	err := s.db.QueryRowContext(ctx, getLastAnswerQuery, userID, taskID, courseID).Scan(
		&ans.UserID,
		&ans.TaskID,
		&ans.CourseID,
		&ans.Status,
		&ans.IsCorrect,
		&ans.GotAnswer,
		&ans.StartedAt,
		&ans.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.ErrObjectNotFound
		}
		return nil, models.ErrScanObject.Wrap(err)
	}

	return &ans, nil
}
