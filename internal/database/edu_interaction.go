package database

import (
	"context"
	"database/sql"
	"intern-flow/internal/models"
)

const (
	addTaskToTrackQuery string = `
		INSERT INTO tasks_track (track_id, task_id, position)
		VALUES ($1, $2, COALESCE((SELECT MAX(position) FROM tasks_track WHERE track_id = $1), -1) + 1);
	`

	removeTaskFromTrackByIDQuery string = `
		DELETE FROM tasks_track 
		WHERE track_id = $1 AND task_id = $2;
	`

	removeTaskFromTrackByPositionQuery string = `
		DELETE FROM tasks_track 
		WHERE track_id = $1 AND position = $2;
	`

	reorderTasksTrackQuery string = `
		UPDATE tasks_track
		SET position = position - 1
		WHERE track_id = $1 AND position > $2;
	`

	swapTasksTrackQuery string = `
		UPDATE tasks_track 
		SET position = CASE 
			WHEN position = $2 THEN $3 
			WHEN position = $3 THEN $2 
		END
		WHERE track_id = $1 AND position IN ($2, $3);
	`

	// COURSE <=> TRACK

	addTrackToCourseQuery string = `
		INSERT INTO tracks_course (course_id, track_id, position)
		VALUES ($1, $2, COALESCE((SELECT MAX(position) FROM tracks_course WHERE course_id = $1), -1) + 1);
	`

	removeTrackFromCourseByIDQuery string = `
		DELETE FROM tracks_course 
		WHERE course_id = $1 AND track_id = $2;
	`

	removeTrackFromCourseByPositionQuery string = `
		DELETE FROM tracks_course 
		WHERE course_id = $1 AND position = $2;
	`

	reorderTracksCourseQuery string = `
		UPDATE tracks_course
		SET position = position - 1
		WHERE course_id = $1 AND position > $2;
	`

	swapTracksCourseQuery string = `
		UPDATE tracks_course 
		SET position = CASE 
			WHEN position = $2 THEN $3 
			WHEN position = $3 THEN $2 
		END
		WHERE course_id = $1 AND position IN ($2, $3);
	`
)

// TRACK <=> TASK

func (s *Storage) AddTaskToTrack(ctx context.Context, trackID, taskID int64) error {
	_, err := s.db.ExecContext(ctx, addTaskToTrackQuery, trackID, taskID)
	if err != nil {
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

func (s *Storage) SwapTasksTrack(ctx context.Context, trackID int64, pos1, pos2 int) error {
	if pos1 == pos2 {
		return nil
	}
	_, err := s.db.ExecContext(ctx, swapTasksTrackQuery, trackID, pos1, pos2)
	if err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}
	return nil
}

// COURSE <=> TRACK

func (s *Storage) AddTrackToCourse(ctx context.Context, courseID, trackID int64) error {
	_, err := s.db.ExecContext(ctx, addTrackToCourseQuery, courseID, trackID)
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

func (s *Storage) SwapTracksCourse(ctx context.Context, courseID int64, pos1, pos2 int) error {
	if pos1 == pos2 {
		return nil
	}
	_, err := s.db.ExecContext(ctx, swapTracksCourseQuery, courseID, pos1, pos2)
	if err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}
	return nil
}
