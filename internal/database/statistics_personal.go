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

