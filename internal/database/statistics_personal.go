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

	getMentorCoursesProgressQuery string = `
		WITH intern_tasks_stats AS (
    		SELECT cmi.course_id, cmi.intern_id, COUNT(DISTINCT t.task_id) AS total_tasks, COUNT(DISTINCT CASE WHEN a.status = 'completed' THEN a.task_id END) AS completed_tasks
			FROM course_mentor_interns cmi
			JOIN tasks t ON cmi.course_id = t.course_id
			LEFT JOIN answers a ON t.task_id = a.task_id AND t.course_id = a.course_id AND a.user_id = cmi.intern_id
			WHERE cmi.mentor_id = $1
			GROUP BY cmi.course_id, cmi.intern_id
			HAVING COUNT(DISTINCT CASE WHEN a.status = 'completed' THEN a.task_id END) > 0
		)
		SELECT c.course_id, c.title, c.description AS short_description, COALESCE(SUM(its.total_tasks), 0)::BIGINT AS total_tasks_sum, COALESCE(SUM(its.completed_tasks), 0)::BIGINT AS completed_tasks_sum
		FROM courses c
		JOIN intern_tasks_stats its ON c.course_id = its.course_id
		GROUP BY c.course_id, c.title, c.description;
	`

	getSpectatingCoursesProgressQuery string = `
		WITH active_intern_stats AS (
			SELECT cu.course_id, cu.user_id AS intern_id, COUNT(DISTINCT t.task_id) AS total_tasks, COUNT(DISTINCT CASE WHEN a.status = 'completed' THEN a.task_id END) AS completed_tasks
			FROM course_users cu
			JOIN tasks t ON cu.course_id = t.course_id
			LEFT JOIN answers a ON t.task_id = a.task_id AND t.course_id = a.course_id AND a.user_id = cu.user_id
			WHERE cu.user_role = 'intern'
			GROUP BY cu.course_id, cu.user_id
			HAVING COUNT(DISTINCT CASE WHEN a.status = 'completed' THEN a.task_id END) > 0
		)
		SELECT c.course_id, c.title, c.description AS short_description, COALESCE(SUM(ais.total_tasks), 0)::BIGINT AS total_tasks_sum, COALESCE(SUM(ais.completed_tasks), 0)::BIGINT AS completed_tasks_sum
		FROM course_users cu_spec
		JOIN courses c ON cu_spec.course_id = c.course_id
		LEFT JOIN active_intern_stats ais ON c.course_id = ais.course_id
		WHERE cu_spec.user_id = $1 AND cu_spec.user_role = 'spectator'
		GROUP BY c.course_id, c.title, c.description;
	`

	getCreatedCoursesProgressQuery string = `
		WITH active_intern_stats AS (
			SELECT cu.course_id, cu.user_id AS intern_id, COUNT(DISTINCT t.task_id) AS total_tasks, COUNT(DISTINCT CASE WHEN a.status = 'completed' THEN a.task_id END) AS completed_tasks
			FROM course_users cu
			JOIN tasks t ON cu.course_id = t.task_id
			LEFT JOIN answers a ON t.task_id = a.task_id AND t.course_id = a.course_id AND a.user_id = cu.user_id
			WHERE cu.user_role = 'intern'
			GROUP BY cu.course_id, cu.user_id
			HAVING COUNT(DISTINCT CASE WHEN a.status = 'completed' THEN a.task_id END) > 0
		)
		SELECT c.course_id, c.title, c.description AS short_description, COALESCE(SUM(ais.total_tasks), 0)::BIGINT AS total_tasks_sum, COALESCE(SUM(ais.completed_tasks), 0)::BIGINT AS completed_tasks_sum
		FROM courses c
		LEFT JOIN active_intern_stats ais ON c.course_id = ais.course_id
		WHERE c.creator_id = $1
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

func (s *Storage) GetMentoringCoursesProgress(ctx context.Context, mentorID int64) ([]models.CourseProgress, error) {
	rows, err := s.db.QueryContext(ctx, getMentorCoursesProgressQuery, mentorID)
	if err != nil {
		return nil, fmt.Errorf("failed to query mentoring courses: %w", err)
	}
	defer rows.Close()

	var courses []models.CourseProgress

	for rows.Next() {
		var mc models.CourseProgress
		var totalTasksSum, completedTasksSum int

		err := rows.Scan(
			&mc.CourseID,
			&mc.Title,
			&mc.ShortDescription,
			&totalTasksSum,
			&completedTasksSum,
		)
		if err != nil {
			return nil, fmt.Errorf("Failed scanning progress: %w", err)
		}

		if totalTasksSum > 0 {
			rawPercent := (float64(completedTasksSum) / float64(totalTasksSum)) * 100
			mc.CoursePercentageProgress = math.Round(rawPercent*100) / 100
		} else {
			mc.CoursePercentageProgress = 0.0
		}

		courses = append(courses, mc)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("Rows iteration error: %w", err)
	}

	return courses, nil
}

func (s *Storage) GetSpectatingCoursesProgress(ctx context.Context, spectatorID int64) ([]models.CourseProgress, error) {
	rows, err := s.db.QueryContext(ctx, getSpectatingCoursesProgressQuery, spectatorID)
	if err != nil {
		return nil, fmt.Errorf("failed to query spectating courses: %w", err)
	}
	defer rows.Close()

	var courses []models.CourseProgress

	for rows.Next() {
		var sc models.CourseProgress
		var totalTasksSum, completedTasksSum int

		err := rows.Scan(
			&sc.CourseID,
			&sc.Title,
			&sc.ShortDescription,
			&totalTasksSum,
			&completedTasksSum,
		)
		if err != nil {
			return nil, fmt.Errorf("failed scanning progress: %w", err)
		}

		if totalTasksSum > 0 {
			rawPercent := (float64(completedTasksSum) / float64(totalTasksSum)) * 100
			sc.CoursePercentageProgress = math.Round(rawPercent*100) / 100
		} else {
			sc.CoursePercentageProgress = 0.0
		}

		courses = append(courses, sc)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return courses, nil
}

func (s *Storage) GetCreatedCoursesProgress(ctx context.Context, creatorID int64) ([]models.CourseProgress, error) {
	rows, err := s.db.QueryContext(ctx, getCreatedCoursesProgressQuery, creatorID)
	if err != nil {
		return nil, fmt.Errorf("failed to query created courses: %w", err)
	}
	defer rows.Close()

	var courses []models.CourseProgress

	for rows.Next() {
		var cc models.CourseProgress
		var totalTasksSum, completedTasksSum int

		err := rows.Scan(
			&cc.CourseID,
			&cc.Title,
			&cc.ShortDescription,
			&totalTasksSum,
			&completedTasksSum,
		)
		if err != nil {
			return nil, fmt.Errorf("failed scanning progress: %w", err)
		}

		if totalTasksSum > 0 {
			rawPercent := (float64(completedTasksSum) / float64(totalTasksSum)) * 100
			cc.CoursePercentageProgress = math.Round(rawPercent*100) / 100
		} else {
			cc.CoursePercentageProgress = 0.0
		}

		courses = append(courses, cc)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return courses, nil
}
