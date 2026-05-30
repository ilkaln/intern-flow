package database

import (
	"context"
	"database/sql"
	"errors"
	"intern-flow/internal/models"
	"time"

	"github.com/lib/pq"
)

const (
	areAllTasksBelongToCourseQuery string = `
		SELECT COUNT(DISTINCT tt.task_id)
		FROM track_tasks tt
		JOIN courses c ON c.track_id = tt.track_id -- предполагаем такую связь трека и курса
		WHERE c.course_id = $1 AND tt.task_id = ANY($2::BIGINT[]);
	`
	// addTaskToTrackQuery string = `
	// 	INSERT INTO tasks_track (track_id, task_id, position)
	// 	VALUES ($1, $2, COALESCE((SELECT MAX(position) FROM tasks_track WHERE track_id = $1), -1) + 1);
	// `

	maxTaskPositionQuery string = `
		SELECT COALESCE(MAX(position), 0) 
		FROM track_tasks 
		WHERE track_id = $1;
	`

	shiftTasksByPositionQuery string = `
		UPDATE track_tasks 
		SET position = position + 1 
		WHERE track_id = $1 AND position >= $2;
	`

	insertTaskByPositionQuery string = `
		INSERT INTO track_tasks (track_id, task_id, position) 
		VALUES ($1, $2, $3)
		ON CONFLICT (track_id, task_id) DO UPDATE SET position = EXCLUDED.position;
	`

	addTasksToTrackQuery string = `
		INSERT INTO track_tasks (track_id, task_id, position)
		SELECT $1, unnest($2::bigint[]), unnest($3::int[])
		ON CONFLICT (track_id, task_id) DO NOTHING;
	`

	removeTaskFromTrackByIDQuery string = `
		DELETE FROM tasks_track 
		WHERE track_id = $1 AND task_id = $2;
	`

	removeTaskFromTrackByPositionQuery string = `
		DELETE FROM tasks_track 
		WHERE track_id = $1 AND position = $2;
	`

	removeTasksFromTrackQuery string = `
		DELETE FROM track_tasks 
		WHERE track_id = $1;
	`

	reorderTasksTrackQuery string = `
		UPDATE tasks_track
		SET position = position - 1
		WHERE track_id = $1 AND position > $2;
	`

	// swapTasksTrackQuery string = `
	// 	UPDATE tasks_track
	// 	SET position = CASE
	// 		WHEN position = $2 THEN $3
	// 		WHEN position = $3 THEN $2
	// 	END
	// 	WHERE track_id = $1 AND position IN ($2, $3);
	// `

	// COURSE <=> TRACK

	// addTrackToCourseQuery string = `
	// 	INSERT INTO tracks_course (course_id, track_id, position)
	// 	VALUES ($1, $2, COALESCE((SELECT MAX(position) FROM tracks_course WHERE course_id = $1), -1) + 1);
	// `

	maxTrackPositionQuery string = `
		SELECT COALESCE(MAX(position), 0) 
		FROM course_tracks 
		WHERE course_id = $1;
	`

	shiftTracksByPositionQuery string = `
		UPDATE course_tracks 
		SET position = position + 1 
		WHERE course_id = $1 AND position >= $2;
	`

	insertTrackByPositionQuery string = `
		INSERT INTO course_tracks (course_id, track_id, position) 
		VALUES ($1, $2, $3)
		ON CONFLICT (course_id, track_id) DO UPDATE SET position = EXCLUDED.position;
	`

	addTracksToCourseQuery string = `
		INSERT INTO course_tracks (course_id, track_id, position)
		SELECT $1, unnest($2::bigint[]), unnest($3::int[])
		ON CONFLICT (course_id, track_id) DO NOTHING;
	`

	removeTrackFromCourseByIDQuery string = `
		DELETE FROM tracks_course 
		WHERE course_id = $1 AND track_id = $2;
	`

	removeTrackFromCourseByPositionQuery string = `
		DELETE FROM tracks_course 
		WHERE course_id = $1 AND position = $2;
	`

	removeTracksFromCoursekQuery string = `
		DELETE FROM course_tracks 
		WHERE course_id = $1;
	`

	reorderTracksCourseQuery string = `
		UPDATE tracks_course
		SET position = position - 1
		WHERE course_id = $1 AND position > $2;
	`

	// swapTracksCourseQuery string = `
	// 	UPDATE tracks_course
	// 	SET position = CASE
	// 		WHEN position = $2 THEN $3
	// 		WHEN position = $3 THEN $2
	// 	END
	// 	WHERE course_id = $1 AND position IN ($2, $3);
	// `

	// DEADLINES

	addDeadlinesQuery string = `
		INSERT INTO deadlines (course_id, task_id, deadline)
		SELECT $1, unnested.task_id, unnested.deadline
		FROM UNNEST($2::BIGINT[], $3::TIMESTAMPTZ[]) AS unnested(task_id, deadline)
		ON CONFLICT (course_id, task_id) 
		DO UPDATE SET deadline = EXCLUDED.deadline;
	`

	updateDeadlinesQuery string = `
		UPDATE deadlines AS d
		SET deadline = unnested.deadline
		FROM UNNEST($2::BIGINT[], $3::TIMESTAMPTZ[]) AS unnested(task_id, deadline)
		WHERE d.course_id = $1 AND d.task_id = unnested.task_id;
	`

	removeDeadlinesQuery string = `
		DELETE FROM deadlines
		WHERE course_id = $1 AND task_id = ANY($2::BIGINT[]);
	`

	hasDeadlineQuery string = `
		SELECT EXISTS (
			SELECT 1 
			FROM deadlines 
			WHERE course_id = $1 AND task_id = $2
		);
	`

	getDeadlinesQuery string = `
		SELECT task_id, deadline
		FROM deadlines
		WHERE course_id = $1 AND task_id = ANY($2::BIGINT[])
		ORDER BY task_id ASC;
	`

	getDeadlinesByCourseIDQuery string = `
		SELECT task_id, deadline
		FROM deadlines
		WHERE course_id = $1
		ORDER BY task_id ASC;
	`
)

func (s *Storage) AreAllTasksBelongToCourse(ctx context.Context, courseID int64, taskIDs []int64) (bool, error) {
	var count int
	err := s.db.QueryRowContext(ctx, areAllTasksBelongToCourseQuery, courseID, pq.Array(taskIDs)).Scan(&count)
	if err != nil {
		return false, models.ErrScanObject.Wrap(err)
	}

	return count == len(taskIDs), nil
}

// TRACK <=> TASK

// func (s *Storage) AddTaskToTrack(ctx context.Context, trackID, taskID int64) error {
// 	_, err := s.db.ExecContext(ctx, addTaskToTrackQuery, trackID, taskID)
// 	if err != nil {
// 		return models.ErrDatabaseRequest.Wrap(err)
// 	}
// 	return nil
// }

func (s *Storage) AddTaskToTrackByPosition(ctx context.Context, trackID, taskID int64, position int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.ErrStartTransaction.Wrap(err)
	}

	var maxPosition int

	if err := tx.QueryRowContext(ctx, maxTaskPositionQuery, trackID).Scan(&maxPosition); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return models.ErrScanObject.WrapWithComment(err, "max position")
	}

	if maxPosition == 0 || position > maxPosition+1 {
		position = maxPosition + 1
	}

	if position <= maxPosition {
		if _, err := tx.ExecContext(ctx, shiftTasksByPositionQuery, trackID, position); err != nil {
			return models.ErrDatabaseRequest.WrapWithComment(err, "shift tasks")
		}
	}

	if _, err := s.db.ExecContext(ctx, insertTaskByPositionQuery, trackID, taskID, position); err != nil {
		return models.ErrDatabaseRequest.WrapWithComment(err, "insert task")
	}

	if err := tx.Commit(); err != nil {
		return models.ErrCommitTransaction.Wrap(err)
	}

	return nil
}

func (s *Storage) AddTasksToTrack(ctx context.Context, trackID int64, taskIDs []int64) error {

	if len(taskIDs) < 1 {
		return nil
	}
	positions := make([]int, len(taskIDs))
	for i := range taskIDs {
		positions[i] = i + 1
	}

	if _, err := s.db.ExecContext(ctx, addTasksToTrackQuery, trackID, taskIDs, positions); err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}

	return nil
}

func (s *Storage) RemoveTaskFromTrackByID(ctx context.Context, trackID, taskID int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.ErrStartTransaction.Wrap(err)
	}
	defer tx.Rollback()

	var position int
	err = tx.QueryRowContext(ctx, "SELECT position FROM tasks_track WHERE track_id = $1 AND task_id = $2", trackID, taskID).Scan(&position)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return models.ErrDatabaseRequest.WrapWithComment(err, "find position")
	}

	_, err = tx.ExecContext(ctx, removeTaskFromTrackByIDQuery, trackID, taskID)
	if err != nil {
		return models.ErrDatabaseRequest.WrapWithComment(err, "remove")
	}

	_, err = tx.ExecContext(ctx, reorderTasksTrackQuery, trackID, position)
	if err != nil {
		return models.ErrDatabaseRequest.WrapWithComment(err, "reorder")
	}

	if err := tx.Commit(); err != nil {
		return models.ErrCommitTransaction.Wrap(err)
	}

	return nil
}

func (s *Storage) RemoveTaskFromTrackByPosition(ctx context.Context, trackID int64, position int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.ErrStartTransaction.Wrap(err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, removeTaskFromTrackByPositionQuery, trackID, position)
	if err != nil {
		return models.ErrDatabaseRequest.WrapWithComment(err, "remove")
	}

	_, err = tx.ExecContext(ctx, reorderTasksTrackQuery, trackID, position)
	if err != nil {
		return models.ErrDatabaseRequest.WrapWithComment(err, "reorder")
	}

	if err := tx.Commit(); err != nil {
		return models.ErrCommitTransaction.Wrap(err)
	}

	return nil
}

func (s *Storage) UpdateTrackTasks(ctx context.Context, trackID int64, taskIDs []int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.ErrStartTransaction.Wrap(err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, removeTasksFromTrackQuery, trackID)
	if err != nil {
		return models.ErrDatabaseRequest.WrapWithComment(err, "remove")
	}

	if len(taskIDs) < 1 {
		return nil
	}
	positions := make([]int, len(taskIDs))
	for i := range taskIDs {
		positions[i] = i + 1
	}

	if _, err := tx.ExecContext(ctx, addTasksToTrackQuery, trackID, taskIDs, positions); err != nil {
		return models.ErrDatabaseRequest.WrapWithComment(err, "add")
	}

	if err := tx.Commit(); err != nil {
		return models.ErrCommitTransaction.Wrap(err)
	}

	return nil
}

// func (s *Storage) SwapTasksTrack(ctx context.Context, trackID int64, pos1, pos2 int) error {
// 	if pos1 == pos2 {
// 		return nil
// 	}
// 	_, err := s.db.ExecContext(ctx, swapTasksTrackQuery, trackID, pos1, pos2)
// 	if err != nil {
// 		return models.ErrDatabaseRequest.Wrap(err)
// 	}
// 	return nil
// }

// COURSE <=> TRACK

// func (s *Storage) AddTrackToCourse(ctx context.Context, courseID, trackID int64) error {
// 	_, err := s.db.ExecContext(ctx, addTrackToCourseQuery, courseID, trackID)
// 	if err != nil {
// 		return models.ErrDatabaseRequest.Wrap(err)
// 	}
// 	return nil
// }

func (s *Storage) AddTrackToCourseByPosition(ctx context.Context, courseID, trackID int64, position int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.ErrStartTransaction.Wrap(err)
	}

	var maxPosition int

	if err := s.db.QueryRowContext(ctx, maxTrackPositionQuery, courseID).Scan(&maxPosition); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return models.ErrScanObject.WrapWithComment(err, "max position")
	}

	if maxPosition == 0 || position > maxPosition+1 {
		position = maxPosition + 1
	}

	if position <= maxPosition {
		if _, err := s.db.ExecContext(ctx, shiftTracksByPositionQuery, courseID, position); err != nil {
			return models.ErrDatabaseRequest.WrapWithComment(err, "shift tracks")
		}
	}

	if _, err := s.db.ExecContext(ctx, insertTrackByPositionQuery, courseID, trackID, position); err != nil {
		return models.ErrDatabaseRequest.WrapWithComment(err, "insert track")
	}

	if err := tx.Commit(); err != nil {
		return models.ErrCommitTransaction.Wrap(err)
	}

	return nil
}

func (s *Storage) AddTracksToCourse(ctx context.Context, courseID int64, trackIDs []int64) error {
	if len(trackIDs) == 0 {
		return nil
	}

	positions := make([]int, len(trackIDs))
	for i := range trackIDs {
		positions[i] = i + 1
	}

	_, err := s.db.ExecContext(ctx, addTracksToCourseQuery, courseID, trackIDs, positions)
	if err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}
	return nil
}

func (s *Storage) RemoveTrackFromCourseByID(ctx context.Context, courseID, trackID int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.ErrStartTransaction.Wrap(err)
	}
	defer tx.Rollback()

	var position int
	err = tx.QueryRowContext(ctx, "SELECT position FROM tracks_course WHERE course_id = $1 AND track_id = $2", courseID, trackID).Scan(&position)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return models.ErrDatabaseRequest.WrapWithComment(err, "find position")
	}

	_, err = tx.ExecContext(ctx, removeTrackFromCourseByIDQuery, courseID, trackID)
	if err != nil {
		return models.ErrDatabaseRequest.WrapWithComment(err, "remove")
	}

	_, err = tx.ExecContext(ctx, reorderTracksCourseQuery, courseID, position)
	if err != nil {
		return models.ErrDatabaseRequest.WrapWithComment(err, "reorder")
	}

	if err := tx.Commit(); err != nil {
		return models.ErrCommitTransaction.Wrap(err)
	}

	return nil
}

func (s *Storage) RemoveTrackFromCourseByPosition(ctx context.Context, courseID int64, position int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.ErrStartTransaction.Wrap(err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, removeTrackFromCourseByPositionQuery, courseID, position)
	if err != nil {
		return models.ErrDatabaseRequest.WrapWithComment(err, "remove")
	}

	_, err = tx.ExecContext(ctx, reorderTracksCourseQuery, courseID, position)
	if err != nil {
		return models.ErrDatabaseRequest.WrapWithComment(err, "reorder")
	}

	if err := tx.Commit(); err != nil {
		return models.ErrCommitTransaction.Wrap(err)
	}

	return nil
}

func (s *Storage) UpdateCourseTracks(ctx context.Context, trackID int64, taskIDs []int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.ErrStartTransaction.Wrap(err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, removeTracksFromCoursekQuery, trackID)
	if err != nil {
		return models.ErrDatabaseRequest.WrapWithComment(err, "remove")
	}

	if len(taskIDs) < 1 {
		return nil
	}
	positions := make([]int, len(taskIDs))
	for i := range taskIDs {
		positions[i] = i + 1
	}

	if _, err := tx.ExecContext(ctx, addTracksToCourseQuery, trackID, taskIDs, positions); err != nil {
		return models.ErrDatabaseRequest.WrapWithComment(err, "add")
	}

	if err := tx.Commit(); err != nil {
		return models.ErrCommitTransaction.Wrap(err)
	}

	return nil
}

// func (s *Storage) SwapTracksCourse(ctx context.Context, courseID int64, pos1, pos2 int) error {
// 	if pos1 == pos2 {
// 		return nil
// 	}
// 	_, err := s.db.ExecContext(ctx, swapTracksCourseQuery, courseID, pos1, pos2)
// 	if err != nil {
// 		return models.ErrDatabaseRequest.Wrap(err)
// 	}
// 	return nil
// }

// COURSE <=> TASK (DEADLINES)

func (s *Storage) AddDeadlines(ctx context.Context, courseID int64, taskIDs []int64, deadlines []time.Time) error {
	if len(taskIDs) != len(deadlines) {
		return models.ErrMismatchedSliceLength
	}

	if len(taskIDs) == 0 {
		return nil
	}

	_, err := s.db.ExecContext(ctx, addDeadlinesQuery, courseID, pq.Array(taskIDs), pq.Array(deadlines))
	if err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}

	return nil
}

func (s *Storage) UpdateDeadlines(ctx context.Context, courseID int64, taskIDs []int64, newDeadlines []time.Time) error {
	if len(taskIDs) != len(newDeadlines) {
		return models.ErrMismatchedSliceLength
	}

	if len(taskIDs) == 0 {
		return nil
	}

	_, err := s.db.ExecContext(ctx, updateDeadlinesQuery, courseID, pq.Array(taskIDs), pq.Array(newDeadlines))
	if err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}

	return nil
}

func (s *Storage) RemoveDeadlines(ctx context.Context, courseID int64, taskIDs []int64) error {
	if len(taskIDs) == 0 {
		return nil
	}

	_, err := s.db.ExecContext(ctx, removeDeadlinesQuery, courseID, pq.Array(taskIDs))
	if err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}

	return nil
}

func (s *Storage) HasDeadline(ctx context.Context, courseID, taskID int64) (bool, error) {
	var exists bool

	err := s.db.QueryRowContext(ctx, hasDeadlineQuery, courseID, taskID).Scan(&exists)
	if err != nil {
		return false, models.ErrScanObject.Wrap(err)
	}

	return exists, nil
}

func (s *Storage) GetDeadlines(ctx context.Context, courseID int64, taskIDs []int64) ([]models.TaskDeadline, error) {
	if len(taskIDs) == 0 {
		return make([]models.TaskDeadline, 0), nil
	}

	rows, err := s.db.QueryContext(ctx, getDeadlinesQuery, courseID, pq.Array(taskIDs))
	if err != nil {
		return nil, models.ErrDatabaseRequest.Wrap(err)
	}
	defer rows.Close()

	deadlines := make([]models.TaskDeadline, 0)

	for rows.Next() {
		var td models.TaskDeadline

		err := rows.Scan(
			&td.TaskID,
			&td.Deadline,
		)
		if err != nil {
			return nil, models.ErrScanObject.Wrap(err)
		}

		deadlines = append(deadlines, td)
	}

	if err = rows.Err(); err != nil {
		return nil, models.ErrRowsIteration.Wrap(err)
	}

	return deadlines, nil
}

func (s *Storage) GetDeadlinesByCourseID(ctx context.Context, courseID int64) ([]models.TaskDeadline, error) {
	rows, err := s.db.QueryContext(ctx, getDeadlinesByCourseIDQuery, courseID)
	if err != nil {
		return nil, models.ErrDatabaseRequest.Wrap(err)
	}
	defer rows.Close()

	deadlines := make([]models.TaskDeadline, 0)

	for rows.Next() {
		var td models.TaskDeadline

		err := rows.Scan(
			&td.TaskID,
			&td.Deadline,
		)
		if err != nil {
			return nil, models.ErrScanObject.Wrap(err)
		}

		deadlines = append(deadlines, td)
	}

	if err = rows.Err(); err != nil {
		return nil, models.ErrRowsIteration.Wrap(err)
	}

	return deadlines, nil
}
