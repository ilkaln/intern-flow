package database

import (
	"context"
	"database/sql"
	"intern-flow/internal/models"
	"math"
	"time"
)

const (
	getMentorCoursesProgressQuery string = `
		WITH intern_tasks_stats AS (
            SELECT cmi.course_id, cmi.intern_id, 
				COUNT(DISTINCT t.task_id) AS total_tasks, 
				COUNT(DISTINCT CASE WHEN a.status = 'completed' THEN a.task_id END) AS completed_tasks
            FROM course_mentor_interns cmi
            LEFT JOIN course_tracks ct ON cmi.course_id = ct.course_id
            LEFT JOIN track_tasks tt ON ct.track_id = tt.track_id
            LEFT JOIN tasks t ON tt.task_id = t.task_id
            LEFT JOIN answers a ON t.task_id = a.task_id AND a.course_id = cmi.course_id AND a.user_id = cmi.intern_id
            WHERE cmi.mentor_id = $1
            GROUP BY cmi.course_id, cmi.intern_id
            HAVING COUNT(DISTINCT CASE WHEN a.status = 'completed' THEN a.task_id END) > 0
        )
        SELECT 
            c.course_id, 
            c.name AS title,
            c.description AS short_description, 
            COALESCE(SUM(its.total_tasks), 0)::BIGINT AS total_tasks_sum, 
            COALESCE(SUM(its.completed_tasks), 0)::BIGINT AS completed_tasks_sum
        FROM courses c
        JOIN intern_tasks_stats its ON c.course_id = its.course_id
        GROUP BY c.course_id, c.name, c.description;
    `

	getSpectatingCoursesProgressQuery string = `
		WITH active_intern_stats AS (
            SELECT cu.course_id, cu.user_id AS intern_id, 
                COUNT(DISTINCT t.task_id) AS total_tasks, 
                COUNT(DISTINCT CASE WHEN a.status = 'completed' THEN a.task_id END) AS completed_tasks
            FROM course_users cu
            LEFT JOIN course_tracks ct ON cu.course_id = ct.course_id
            LEFT JOIN track_tasks tt ON ct.track_id = tt.track_id
            LEFT JOIN tasks t ON tt.task_id = t.task_id
            LEFT JOIN answers a ON t.task_id = a.task_id AND a.course_id = cu.course_id AND a.user_id = cu.user_id
            WHERE cu.user_role = 'intern'
            GROUP BY cu.course_id, cu.user_id
            HAVING COUNT(DISTINCT CASE WHEN a.status = 'completed' THEN a.task_id END) > 0
        )
        SELECT c.course_id, c.name AS title, c.description AS short_description, 
            COALESCE(SUM(ais.total_tasks), 0)::BIGINT AS total_tasks_sum, 
            COALESCE(SUM(ais.completed_tasks), 0)::BIGINT AS completed_tasks_sum
        FROM course_users cu_spec
        JOIN courses c ON cu_spec.course_id = c.course_id
        LEFT JOIN active_intern_stats ais ON c.course_id = ais.course_id
        WHERE cu_spec.user_id = $1 AND cu_spec.user_role = 'spectator'
        GROUP BY c.course_id, c.name, c.description;
    `

	getCreatedCoursesProgressQuery string = `
		WITH active_intern_stats AS (
            SELECT cu.course_id, cu.user_id AS intern_id, 
                COUNT(DISTINCT t.task_id) AS total_tasks, 
                COUNT(DISTINCT CASE WHEN a.status = 'completed' THEN a.task_id END) AS completed_tasks
            FROM course_users cu
            LEFT JOIN course_tracks ct ON cu.course_id = ct.course_id
            LEFT JOIN track_tasks tt ON ct.track_id = tt.track_id
            LEFT JOIN tasks t ON tt.task_id = t.task_id
            LEFT JOIN answers a ON t.task_id = a.task_id AND a.course_id = cu.course_id AND a.user_id = cu.user_id
            WHERE cu.user_role = 'intern'
            GROUP BY cu.course_id, cu.user_id
            HAVING COUNT(DISTINCT CASE WHEN a.status = 'completed' THEN a.task_id END) > 0
        )
        SELECT c.course_id, c.name AS title, c.description AS short_description, 
            COALESCE(SUM(ais.total_tasks), 0)::BIGINT AS total_tasks_sum, 
            COALESCE(SUM(ais.completed_tasks), 0)::BIGINT AS completed_tasks_sum
        FROM courses c
        LEFT JOIN active_intern_stats ais ON c.course_id = ais.course_id
        WHERE c.creator_id = $1
        GROUP BY c.course_id, c.name, c.description;
    `

	getCourseTracksStatsProgressQuery string = `
		WITH active_intern_track_stats AS (
            SELECT tt.track_id, cu.user_id AS intern_id, 
                COUNT(DISTINCT tt.task_id) AS total_tasks, 
                COUNT(DISTINCT CASE WHEN a.status = 'completed' THEN tt.task_id END) AS completed_tasks
            FROM course_users cu
            JOIN course_tracks ct ON cu.course_id = ct.course_id
            JOIN track_tasks tt ON ct.track_id = tt.track_id
            LEFT JOIN answers a ON tt.task_id = a.task_id AND a.course_id = cu.course_id AND a.user_id = cu.user_id
            WHERE cu.course_id = $1 AND cu.user_role = 'intern'
            GROUP BY tt.track_id, cu.user_id
            HAVING COUNT(DISTINCT CASE WHEN a.status = 'completed' THEN tt.task_id END) > 0
        )
        SELECT tr.track_id, tr.name AS title, tr.description AS short_description, 
            COALESCE(SUM(aits.total_tasks), 0)::BIGINT AS total_tasks_sum, 
            COALESCE(SUM(aits.completed_tasks), 0)::BIGINT AS completed_tasks_sum
        FROM course_tracks ct
        JOIN tracks tr ON ct.track_id = tr.track_id
        LEFT JOIN active_intern_track_stats aits ON tr.track_id = aits.track_id
        WHERE ct.course_id = $1
        GROUP BY tr.track_id, tr.name, tr.description;
    `

	getTrackTasksStatsProgressQuery string = `
		WITH started_interns AS (
            SELECT COUNT(DISTINCT cu.user_id) AS active_count
            FROM course_users cu
            JOIN answers a ON cu.user_id = a.user_id AND cu.course_id = a.course_id
            WHERE cu.course_id = $1 AND cu.user_role = 'intern' AND a.status = 'completed'
        ),
        task_completions AS (
            SELECT a.task_id, COUNT(DISTINCT a.user_id) AS completed_count
            FROM answers a
            WHERE a.course_id = $1 AND a.status = 'completed'
            GROUP BY a.task_id
        )
        SELECT t.task_id, t.name, t.description, t.type, t.time_limit, 
            COALESCE(tc.completed_count, 0)::BIGINT AS completed_count, 
            COALESCE(si.active_count, 0)::BIGINT AS total_active_interns, d.deadline
        FROM track_tasks tt
        JOIN tasks t ON tt.task_id = t.task_id
        LEFT JOIN task_completions tc ON t.task_id = tc.task_id
        LEFT JOIN deadlines d ON t.task_id = d.task_id AND d.course_id = $1
        CROSS JOIN started_interns si
        WHERE tt.track_id = $2
        ORDER BY tt.position ASC;
	`
)

func (s *Storage) GetMentoringCoursesProgress(ctx context.Context, mentorID int64) ([]models.CourseProgress, error) {
	rows, err := s.db.QueryContext(ctx, getMentorCoursesProgressQuery, mentorID)
	if err != nil {
		return nil, models.ErrDatabaseRequest.Wrap(err)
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
			return nil, models.ErrScanObject.Wrap(err)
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
		return nil, models.ErrRowsIteration.Wrap(err)
	}

	return courses, nil
}

func (s *Storage) GetSpectatingCoursesProgress(ctx context.Context, spectatorID int64) ([]models.CourseProgress, error) {
	rows, err := s.db.QueryContext(ctx, getSpectatingCoursesProgressQuery, spectatorID)
	if err != nil {
		return nil, models.ErrDatabaseRequest.Wrap(err)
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
			return nil, models.ErrScanObject.Wrap(err)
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
		return nil, models.ErrRowsIteration.Wrap(err)
	}

	return courses, nil
}

func (s *Storage) GetCreatedCoursesProgress(ctx context.Context, creatorID int64) ([]models.CourseProgress, error) {
	rows, err := s.db.QueryContext(ctx, getCreatedCoursesProgressQuery, creatorID)
	if err != nil {
		return nil, models.ErrDatabaseRequest.Wrap(err)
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
			return nil, models.ErrScanObject.Wrap(err)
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
		return nil, models.ErrRowsIteration.Wrap(err)
	}

	return courses, nil
}

func (s *Storage) GetCourseTracksStatsProgress(ctx context.Context, courseID int64) ([]models.TrackStatsProgress, error) {
	rows, err := s.db.QueryContext(ctx, getCourseTracksStatsProgressQuery, courseID)
	if err != nil {
		return nil, models.ErrDatabaseRequest.Wrap(err)
	}
	defer rows.Close()

	var tracks []models.TrackStatsProgress

	for rows.Next() {
		var ts models.TrackStatsProgress
		var totalTasksSum, completedTasksSum int

		err := rows.Scan(
			&ts.TrackID,
			&ts.Title,
			&ts.ShortDescription,
			&totalTasksSum,
			&completedTasksSum,
		)
		if err != nil {
			return nil, models.ErrScanObject.Wrap(err)
		}

		if totalTasksSum > 0 {
			rawPercent := (float64(completedTasksSum) / float64(totalTasksSum)) * 100
			ts.TrackPercentageProgress = math.Round(rawPercent*100) / 100
		} else {
			ts.TrackPercentageProgress = 0.0
		}

		tracks = append(tracks, ts)
	}

	if err = rows.Err(); err != nil {
		return nil, models.ErrRowsIteration.Wrap(err)
	}

	return tracks, nil
}

func (s *Storage) GetTrackTasksStatsProgress(ctx context.Context, courseID, trackID int64) ([]models.TaskStatsProgress, error) {
	rows, err := s.db.QueryContext(ctx, getTrackTasksStatsProgressQuery, courseID, trackID)
	if err != nil {
		return nil, models.ErrDatabaseRequest.Wrap(err)
	}
	defer rows.Close()

	tasks := make([]models.TaskStatsProgress, 0)

	for rows.Next() {
		var (
			tsp                                models.TaskStatsProgress
			completedCount, totalActiveInterns int
			limitNanoseconds                   int64
			deadlineNull                       sql.NullTime
		)

		err := rows.Scan(
			&tsp.TaskID,
			&tsp.Name,
			&tsp.Description,
			&tsp.Type,
			&limitNanoseconds,
			&completedCount,
			&totalActiveInterns,
			&deadlineNull,
		)
		if err != nil {
			return nil, models.ErrScanObject.Wrap(err)
		}

		tsp.TimeLimit = time.Duration(limitNanoseconds)

		if deadlineNull.Valid {
			tsp.Deadline = deadlineNull.Time
		}

		if totalActiveInterns > 0 {
			rawPercent := (float64(completedCount) / float64(totalActiveInterns)) * 100
			tsp.TaskPercentageProgress = math.Round(rawPercent*100) / 100
		} else {
			tsp.TaskPercentageProgress = 0.0
		}

		tasks = append(tasks, tsp)
	}

	if err = rows.Err(); err != nil {
		return nil, models.ErrRowsIteration.Wrap(err)
	}

	return tasks, nil
}
