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

	getTasksForReviewQuery string = `
		SELECT cmi.intern_id, u.name AS intern_name, u.surname AS intern_surname, a.task_id, t.name AS task_name, a.status, a.updated_at
		FROM course_mentor_interns cmi
		JOIN answers a ON cmi.course_id = a.course_id AND cmi.intern_id = a.user_id
		JOIN tasks t ON a.task_id = t.task_id
		LEFT JOIN users u ON cmi.intern_id = u.user_id
		WHERE cmi.course_id = $1 AND cmi.mentor_id = $2 AND a.status = 'under_review'
		ORDER BY a.updated_at ASC;
	`

	getInternAnswerRowQuery string = `
		SELECT user_id, task_id, course_id, status, is_correct, got_answer, started_at, updated_at
		FROM answers
		WHERE user_id = $1 AND task_id = $2 AND course_id = $3;
	`

	updateAnswerByMentorQuery string = `
		UPDATE answers
		SET status = $4, is_correct = $5, updated_at = $6
		WHERE user_id = $1 AND task_id = $2 AND course_id = $3 AND status = 'under_review'::answer_status_enum;
	`

	getLastMentorReviewQuery string = `
		SELECT cmi.mentor_id, a.status, ah.is_correct, ah.created_at, ah.got_answer
		FROM answers a
		JOIN course_mentor_interns cmi ON a.course_id = cmi.course_id AND a.user_id = cmi.intern_id
		JOIN answer_history ah ON a.course_id = ah.course_id AND a.task_id = ah.task_id AND a.user_id = ah.user_id AND ah.author_id = cmi.mentor_id
		WHERE a.user_id = $1 AND a.task_id = $2 AND a.course_id = $3 AND a.status IN ('completed'::answer_status_enum, 'needs_updates'::answer_status_enum);
	`

	getInternHistoryTasksQuery string = `
		SELECT DISTINCT ah.task_id
		FROM answer_history ah
		JOIN tasks t ON ah.task_id = t.task_id
		WHERE ah.user_id = $1 
		AND ah.course_id = $2 
		AND t.type = $3;
	`

	getMentorHistoryTasksQuery string = `
		SELECT DISTINCT task_id
		FROM answer_history
		WHERE user_id = $1 
		AND course_id = $2 
		AND author_id = $3;
	`

	getTaskHistoryQuery string = `
		SELECT history_id, user_id, task_id, course_id, author_id, status, is_correct, got_answer, created_at
		FROM answer_history
		WHERE user_id = $1 AND task_id = $2 AND course_id = $3
		AND EXISTS (
			SELECT 1 
			FROM answer_history 
			WHERE user_id = $1 AND task_id = $2 AND course_id = $3
				AND (user_id = $4 OR author_id = $4)
		)
		ORDER BY created_at ASC;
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

func (s *Storage) GetMentorTasksForReview(ctx context.Context, mentorID, courseID int64) ([]models.ReviewTaskItem, error) {
	rows, err := s.db.QueryContext(ctx, getTasksForReviewQuery, courseID, mentorID)
	if err != nil {
		return nil, models.ErrDatabaseRequest.Wrap(err)
	}
	defer rows.Close()

	var items []models.ReviewTaskItem
	for rows.Next() {
		var item models.ReviewTaskItem
		err := rows.Scan(&item.InternID, &item.InternName, &item.InternSurame, &item.TaskID, &item.TaskName, &item.Status, &item.UpdatedAt)
		if err != nil {
			return nil, models.ErrScanObject.Wrap(err)
		}
		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, models.ErrRowsIteration.Wrap(err)
	}

	return items, nil
}

func (s *Storage) GetInternAnswerRow(ctx context.Context, internID, taskID, courseID int64) (*models.DBAnswer, error) {
	var ans models.DBAnswer
	err := s.db.QueryRowContext(ctx, getInternAnswerRowQuery, internID, taskID, courseID).Scan(
		&ans.UserID, &ans.TaskID, &ans.CourseID, &ans.Status, &ans.IsCorrect, &ans.GotAnswer, &ans.StartedAt, &ans.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.ErrObjectNotFound
		}
		return nil, models.ErrScanObject.Wrap(err)
	}
	return &ans, nil
}

func (s *Storage) SaveMentorReview(ctx context.Context, internID, taskID, courseID, mentorID int64,
	status models.AnswerStatus, isCorrect models.CorrectAnsStatus, reviewBytes []byte) error {

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.ErrStartTransaction.Wrap(err)
	}
	defer tx.Rollback()

	now := time.Now()

	res, err := tx.ExecContext(ctx, updateAnswerByMentorQuery, internID, taskID, courseID, status, isCorrect, now)
	if err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}

	if affected, err := res.RowsAffected(); err != nil {
		return models.ErrRowsAffected.Wrap(err)
	} else if affected == 0 {
		return models.ErrNoChanges
	}

	_, err = tx.ExecContext(ctx, saveHistoryQuery, internID, taskID, courseID, mentorID, status, isCorrect, reviewBytes, now)
	if err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}

	if err := tx.Commit(); err != nil {
		return models.ErrCommitTransaction.Wrap(err)
	}

	return nil
}

func (s *Storage) GetLastMentorReview(ctx context.Context, userID, taskID, courseID int64) (*models.DBMentorReview, error) {
	var rev models.DBMentorReview
	err := s.db.QueryRowContext(ctx, getLastMentorReviewQuery, userID, taskID, courseID).Scan(
		&rev.MentorID,
		&rev.Status,
		&rev.IsCorrect,
		&rev.CreatedAt,
		&rev.GotResponse,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.ErrObjectNotFound
		}
		return nil, models.ErrScanObject.Wrap(err)
	}
	return &rev, nil
}

func (s *Storage) GetInternHistoryTasks(ctx context.Context, internID, courseID int64, taskType string) ([]int64, error) {
	rows, err := s.db.QueryContext(ctx, getInternHistoryTasksQuery, internID, courseID, taskType)
	if err != nil {
		return nil, models.ErrDatabaseRequest.Wrap(err)
	}
	defer rows.Close()

	var taskIDs []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, models.ErrScanObject.Wrap(err)
		}
		taskIDs = append(taskIDs, id)
	}
	if err = rows.Err(); err != nil {
		return nil, models.ErrRowsIteration.Wrap(err)
	}
	return taskIDs, nil
}

func (s *Storage) GetMentorHistoryTasks(ctx context.Context, internID, courseID, mentorID int64) ([]int64, error) {
	rows, err := s.db.QueryContext(ctx, getMentorHistoryTasksQuery, internID, courseID, mentorID)
	if err != nil {
		return nil, models.ErrDatabaseRequest.Wrap(err)
	}
	defer rows.Close()

	var taskIDs []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, models.ErrScanObject.Wrap(err)
		}
		taskIDs = append(taskIDs, id)
	}
	if err = rows.Err(); err != nil {
		return nil, models.ErrRowsIteration.Wrap(err)
	}
	return taskIDs, nil
}

func (s *Storage) GetTaskHistory(ctx context.Context, internID, taskID, courseID, requestingUserID int64) ([]models.DBHistoryRow, error) {
	rows, err := s.db.QueryContext(ctx, getTaskHistoryQuery, internID, taskID, courseID, requestingUserID)
	if err != nil {
		return nil, models.ErrDatabaseRequest.Wrap(err)
	}
	defer rows.Close()

	var history []models.DBHistoryRow
	for rows.Next() {
		var r models.DBHistoryRow
		err := rows.Scan(
			&r.HistoryID,
			&r.UserID,
			&r.TaskID,
			&r.CourseID,
			&r.AuthorID,
			&r.Status,
			&r.IsCorrect,
			&r.GotAnswer,
			&r.CreatedAt,
		)
		if err != nil {
			return nil, models.ErrScanObject.Wrap(err)
		}
		history = append(history, r)
	}

	if err = rows.Err(); err != nil {
		return nil, models.ErrRowsIteration.Wrap(err)
	}

	return history, nil
}
