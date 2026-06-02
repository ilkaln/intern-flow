package database

import (
	"context"
	"database/sql"
	"intern-flow/internal/models"
	"math"
	"time"
)

const (
	getInternCoursesProgressQuery string = `
        SELECT 
            c.course_id, 
            c.name AS title, -- в схеме таблицы courses колонка называется name, делаем алиас title
            c.description AS short_description, 
            COUNT(DISTINCT t.task_id) AS total_tasks, 
            COUNT(DISTINCT CASE WHEN a.status = 'completed' THEN a.task_id END) AS completed_tasks
        FROM course_users cu
        JOIN courses c ON cu.course_id = c.course_id
        LEFT JOIN course_tracks ct ON c.course_id = ct.course_id
        LEFT JOIN track_tasks tt ON ct.track_id = tt.track_id
        LEFT JOIN tasks t ON tt.task_id = t.task_id
        LEFT JOIN answers a ON t.task_id = a.task_id AND a.user_id = cu.user_id
        WHERE cu.user_id = $1 AND cu.user_role = 'intern'
        GROUP BY c.course_id, c.name, c.description;
    `

	getInternCourseTracksProgressQuery string = `
        SELECT 
            tr.track_id, 
            tr.name AS title, 
            tr.description AS short_description, 
            COUNT(DISTINCT t.task_id) AS total_tasks, 
            COUNT(DISTINCT CASE WHEN a.status = 'completed' THEN a.task_id END) AS completed_tasks
        FROM course_tracks ct
        JOIN tracks tr ON ct.track_id = tr.track_id
        LEFT JOIN track_tasks tt ON tr.track_id = tt.track_id
        LEFT JOIN tasks t ON tt.task_id = t.task_id
        LEFT JOIN answers a ON t.task_id = a.task_id AND a.user_id = $2 AND a.course_id = ct.course_id
        WHERE ct.course_id = $1
        GROUP BY tr.track_id, tr.name, tr.description;
    `

	getInternTrackTasksProgressQuery string = `
        SELECT 
            t.task_id, 
            t.name, 
            t.description, 
            t.type, 
            t.time_limit, 
            COALESCE(a.status, 'not_started') AS personal_task_status, 
            d.deadline
        FROM track_tasks tt
        JOIN tasks t ON tt.task_id = t.task_id
        LEFT JOIN deadlines d ON t.task_id = d.task_id AND d.course_id = $1
        LEFT JOIN answers a ON t.task_id = a.task_id AND a.course_id = $1 AND a.user_id = $3
        WHERE tt.track_id = $2
        ORDER BY tt.position ASC;
    `
)

func (s *Storage) GetInternCoursesProgress(ctx context.Context, userID int64) ([]models.InternCourseProgress, error) {

	rows, err := s.db.QueryContext(ctx, getInternCoursesProgressQuery, userID)
	if err != nil {
		return nil, models.ErrDatabaseRequest.Wrap(err)
	}
	defer rows.Close()

	var results []models.InternCourseProgress

	for rows.Next() {
		var cp models.InternCourseProgress
		var totalTasks, completedTasks int

		err := rows.Scan(
			&cp.CourseID,
			&cp.Title,
			&cp.ShortDescription,
			&totalTasks,
			&completedTasks,
		)
		if err != nil {
			return nil, models.ErrScanObject.Wrap(err)
		}

		if totalTasks > 0 {
			rawPercent := (float64(completedTasks) / float64(totalTasks)) * 100
			cp.PersonalPercentageProgress = math.Round(rawPercent*100) / 100
		} else {
			cp.PersonalPercentageProgress = 0.0
		}

		results = append(results, cp)
	}

	if err = rows.Err(); err != nil {
		return nil, models.ErrRowsIteration.Wrap(err)
	}

	return results, nil
}

func (s *Storage) GetInternCourseTracksProgress(ctx context.Context, courseID, userID int64) ([]models.TrackProgress, error) {
	rows, err := s.db.QueryContext(ctx, getInternCourseTracksProgressQuery, courseID, userID)
	if err != nil {
		return nil, models.ErrDatabaseRequest.Wrap(err)
	}
	defer rows.Close()

	var tracks []models.TrackProgress

	for rows.Next() {
		var tp models.TrackProgress
		var totalTasks, completedTasks int

		err := rows.Scan(
			&tp.TrackID,
			&tp.Title,
			&tp.ShortDescription,
			&totalTasks,
			&completedTasks,
		)
		if err != nil {
			return nil, models.ErrScanObject.Wrap(err)
		}

		if totalTasks > 0 {
			rawPercent := (float64(completedTasks) / float64(totalTasks)) * 100
			tp.PersonalPercentageProgress = math.Round(rawPercent*100) / 100
		} else {
			tp.PersonalPercentageProgress = 0.0
		}

		tracks = append(tracks, tp)
	}

	if err = rows.Err(); err != nil {
		return nil, models.ErrRowsIteration.Wrap(err)
	}

	return tracks, nil
}

func (s *Storage) GetInternTrackTasksProgress(ctx context.Context, courseID, trackID, userID int64) ([]models.TaskProgress, error) {
	rows, err := s.db.QueryContext(ctx, getInternTrackTasksProgressQuery, courseID, trackID, userID)
	if err != nil {
		return nil, models.ErrDatabaseRequest.Wrap(err)
	}
	defer rows.Close()

	tasks := make([]models.TaskProgress, 0)

	for rows.Next() {
		var tp models.TaskProgress
		var limitNanoseconds int64
		var deadlineNull sql.NullTime

		err := rows.Scan(
			&tp.TaskID,
			&tp.Name,
			&tp.Description,
			&tp.Type,
			&limitNanoseconds,
			&tp.PersonalTaskStatus,
			&deadlineNull,
		)
		if err != nil {
			return nil, models.ErrScanObject.Wrap(err)
		}

		tp.TimeLimit = time.Duration(limitNanoseconds)

		if deadlineNull.Valid {
			tp.Deadline = deadlineNull.Time
		}

		tasks = append(tasks, tp)
	}

	if err = rows.Err(); err != nil {
		return nil, models.ErrRowsIteration.Wrap(err)
	}

	return tasks, nil
}
