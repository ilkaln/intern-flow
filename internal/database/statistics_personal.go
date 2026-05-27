package database

import (
	"context"
	"fmt"
	"intern-flow/internal/models"
	"math"
)

const (
	getInternCoursesProgressQuery string = `
        SELECT c.course_id, c.title, c.description AS short_description, COUNT(DISTINCT t.task_id) AS total_tasks, COUNT(DISTINCT CASE WHEN a.status = 'completed' THEN a.task_id END) AS completed_tasks
		FROM course_users cu
		JOIN courses c ON cu.course_id = c.course_id
		LEFT JOIN tasks t ON c.course_id = t.course_id
		LEFT JOIN answers a ON t.task_id = a.task_id AND t.course_id = a.course_id AND a.user_id = cu.user_id
		WHERE cu.user_id = $1 AND cu.user_role = 'intern'
		GROUP BY c.course_id, c.title, c.description;
    `

	getInternCourseTracksProgressQuery string = `
		SELECT tr.track_id, tr.name AS title, tr.description AS short_description, COUNT(DISTINCT t.task_id) AS total_tasks, COUNT(DISTINCT CASE WHEN a.status = 'completed' THEN a.task_id END) AS completed_tasks
		FROM tracks tr
		JOIN tasks t ON tr.track_id = t.track_id
		LEFT JOIN answers a ON t.task_id = a.task_id AND t.course_id = a.course_id AND a.user_id = $2
		WHERE t.course_id = $1
		GROUP BY tr.track_id, tr.name, tr.description;
	`

	getInternTrackTasksProgressQuery string = `
		SELECT t.task_id, t.name AS title, t.description AS short_description, COALESCE(a.status, 'not_started') AS personal_task_status
		FROM track_tasks tt
		JOIN tasks t ON tt.task_id = t.task_id
		LEFT JOIN answers a ON t.task_id = a.task_id AND a.course_id = $1 AND a.user_id = $3
		WHERE tt.track_id = $2
		ORDER BY tt.position ASC;
	`
)

func (s *Storage) GetInternCoursesProgress(ctx context.Context, userID int64) ([]models.InternCourseProgress, error) {

	rows, err := s.db.QueryContext(ctx, getInternCoursesProgressQuery, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query courses progress: %w", err)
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
			return nil, fmt.Errorf("Failed scanning progress: %w", err)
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
		return nil, fmt.Errorf("Rows iteration error: %w", err)
	}

	return results, nil
}

func (s *Storage) GetInternCourseTracksProgress(ctx context.Context, courseID, userID int64) ([]models.TrackProgress, error) {
	rows, err := s.db.QueryContext(ctx, getInternCourseTracksProgressQuery, courseID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query course tracks progress: %w", err)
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
			return nil, fmt.Errorf("failed scanning track progress: %w", err)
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
		return nil, fmt.Errorf("Rows iteration error: %w", err)
	}

	return tracks, nil
}

func (s *Storage) GetInternTrackTasksProgress(ctx context.Context, courseID, trackID, userID int64) ([]models.TaskProgress, error) {
	rows, err := s.db.QueryContext(ctx, getInternTrackTasksProgressQuery, courseID, trackID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query track tasks progress: %w", err)
	}
	defer rows.Close()

	var tasks []models.TaskProgress

	for rows.Next() {
		var tp models.TaskProgress

		err := rows.Scan(
			&tp.TaskID,
			&tp.Title,
			&tp.ShortDescription,
			&tp.PersonalTaskStatus,
		)
		if err != nil {
			return nil, fmt.Errorf("failed scanning task progress: %w", err)
		}

		tasks = append(tasks, tp)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("Rows iteration error: %w", err)
	}

	return tasks, nil
}
