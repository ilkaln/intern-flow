package database

import (
	"context"
	"database/sql"
	"intern-flow/internal/models"
)

const (
	getCreatedTasksQuery string = `
		SELECT task_id, creator_id, name, description, type, time_limit, creation_time
		FROM tasks
		WHERE creator_id = $1;
	`

	getCreatedTracksQuery string = `
		SELECT track_id, creator_id, name, description, creation_time
		FROM tracks
		WHERE creator_id = $1;
	`

	// getCreatedCoursesQuery string = `
	// 	SELECT course_id, creator_id, name, description, creation_time
	// 	FROM course
	// 	WHERE creator_id = $1;
	// `

	setUserCourseRoleQuery string = `
		INSERT INTO course_users (course_id, user_id, user_role) 
		VALUES ($1, $2, $3);
		ON CONFLICT (course_id, user_id, user_role) DO NOTHING;
	`

	removeUserFromCourseByRoleQuery string = `
		DELETE FROM course_users 
		WHERE course_id = $1 AND user_id = $2 AND user_role = $3;
	`

	updateUserRoleCourseQuery string = `
		INSERT INTO course_users (course_id, user_id, user_role)
		VALUES ($1, $2, $3)
		ON CONFLICT (course_id, user_id, user_role) 
		DO NOTHING
	`

	// getCourseUsersQuery string = `
	// 	SELECT u.user_id, u.username, u.password_hash, u.name, u.surname, u.role, u.email, u.registration_time
	// 	FROM users u
	// 	JOIN course_users cu ON u.user_id = cu.user_id
	// 	WHERE cu.course_id = $1
	// 	ORDER BY u.surname, u.name;
	// `

	getCourseUsersByRoleQuery string = `
		SELECT u.user_id, u.username, u.password_hash, u.name, u.surname, u.email, u.registration_time
		FROM users u
		JOIN course_users cu ON u.user_id = cu.user_id
		WHERE cu.course_id = $1 AND cu.user_role = $2
		ORDER BY u.surname, u.name;
	`

	getCourseCreatorQuery string = `
		SELECT u.user_id, u.username, u.password_hash, u.name, u.surname, u.email, u.registration_time
		FROM users u
		JOIN courses c ON u.user_id = c.creator_id
		WHERE c.course_id = $1;
	`

	// getUserCoursesByRoleQuery string = `
	// 	SELECT DISTINCT c.course_id, c.creator_id, c.name, c.description, c.attachments, c.creation_time
	// 	FROM courses c
	// 	LEFT JOIN course_users cu ON c.course_id = cu.course_id
	// 	LEFT JOIN users u ON cu.user_id = u.user_id
	// 	WHERE cu.user_id = $1 AND u.role = $2)
	// 	ORDER BY c.name;
	// `

	// getCreatedCoursesQuery string = `
	// 	SELECT course_id, creator_id, name, description, attachments, creation_time
	// 	FROM courses
	// 	WHERE creator_id = $1;
	// `

	isUserOnCourseQuery string = `
		SELECT EXISTS(
			SELECT 1 
			FROM course_users 
			WHERE course_id = $1 AND user_id = $2 AND user_role = $3
		);
	`

	areAllUsersOnCourseByRoleQuery string = `
		SELECT COUNT(1) 
		FROM course_users 
		WHERE course_id = $1 AND user_role = $2 AND user_id = ANY($3);
	`

	getUserRoleCourseQuery string = `
		SELECT user_role
		FROM course_users
		WHERE course_id = $1, user_id = $2;
	`

	attachInternsToMentorQuery string = `
		INSERT INTO course_mentor_interns (course_id, intern_id, mentor_id)
		SELECT $1, unnest($2::bigint[]), $3
		ON CONFLICT (course_id, intern_id) DO UPDATE SET mentor_id = EXCLUDED.mentor_id;
	`

	detachInternssFromMentorQuery string = `
		DELETE FROM course_mentor_interns 
		WHERE course_id = $1 AND mentor_id = $2 AND intern_id = ANY($3);
	`

	detachAllInternsFromMentorQuery string = `
		DELETE FROM course_mentor_interns 
		WHERE course_id = $1 AND mentor_id = $2;
	`

	getMentorInternsQuery string = `
		SELECT cmi.intern_id, u.name AS intern_name, u.surname AS intern_surname
		FROM course_mentor_interns cmi
		LEFT JOIN users u ON cmi.intern_id = u.user_id
		WHERE cmi.course_id = $1 AND cmi.mentor_id = $2
		ORDER BY intern_name ASC;
	`

	areAllUsersAttachedToMentorQuery string = `
		SELECT COUNT(*) 
		FROM course_mentor_interns
		WHERE course_id = $1 AND mentor_id = $2 AND intern_id = ANY($3);
	`
)

func (s *Storage) GetCreatedTasks(ctx context.Context, userID int64) ([]models.TaskInfo, error) {
	rows, err := s.db.QueryContext(ctx, getCreatedTasksQuery, userID)
	if err != nil {
		return nil, models.ErrDatabaseRequest.Wrap(err)
	}
	defer rows.Close()

	var tasks []models.TaskInfo

	for rows.Next() {
		var ti models.TaskInfo

		err := rows.Scan(
			&ti.TaskID,
			&ti.CreatorID,
			&ti.Name,
			&ti.Description,
			&ti.Type,
			&ti.TimeLimit,
			&ti.CreationTime,
		)
		if err != nil {
			return nil, models.ErrScanObject.Wrap(err)
		}

		tasks = append(tasks, ti)
	}

	if err = rows.Err(); err != nil {
		return nil, models.ErrRowsIteration.Wrap(err)
	}

	return tasks, nil
}

func (s *Storage) GetCreatedTracks(ctx context.Context, userID int64) ([]models.TrackInfo, error) {
	rows, err := s.db.QueryContext(ctx, getCreatedTracksQuery, userID)
	if err != nil {
		return nil, models.ErrDatabaseRequest.Wrap(err)
	}
	defer rows.Close()

	var tracks []models.TrackInfo

	for rows.Next() {
		var ti models.TrackInfo

		err := rows.Scan(
			&ti.TrackID,
			&ti.CreatorID,
			&ti.Name,
			&ti.Description,
			&ti.CreationTime,
		)
		if err != nil {
			return nil, models.ErrScanObject.Wrap(err)
		}

		tracks = append(tracks, ti)
	}

	if err = rows.Err(); err != nil {
		return nil, models.ErrRowsIteration.Wrap(err)
	}

	return tracks, nil
}

func (s *Storage) SetUserCourseRole(ctx context.Context, role *models.UserRole, userID int64) error {
	if _, err := s.db.ExecContext(ctx, setUserCourseRoleQuery, role.CourseID, userID, role.Role); err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}
	return nil
}

func (s *Storage) RemoveUserCourseRole(ctx context.Context, role *models.UserRole, userID int64) error {
	result, err := s.db.ExecContext(ctx, removeUserFromCourseByRoleQuery, role.CourseID, userID, role.Role)
	if err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}

	if rowsAffected, err := result.RowsAffected(); err != nil {
		return models.ErrRowsAffected.Wrap(err)
	} else if rowsAffected == 0 {
		return models.ErrNoChanges
	}
	return nil
}

func (s *Storage) UpdateUserRoleCourse(ctx context.Context, tx *sql.Tx, userID int64, role *models.UserRole) error {
	if _, err := tx.ExecContext(ctx, updateUserRoleCourseQuery, role.CourseID, userID, role.Role); err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}
	return nil
}

// func (s *Storage) GetCourseUsers(ctx context.Context, courseID int64) ([]models.User, error) {
// 	rows, err := s.db.QueryContext(ctx, getCourseUsersQuery, courseID)
// 	if err != nil {
// 		return nil, models.ErrDatabaseRequest.Wrap(err)
// 	}
// 	defer rows.Close()
// 	users := make([]models.User, 0)
// 	for rows.Next() {
// 		var u models.User
// 		if err := rows.Scan(&u.UserID, &u.Username, &u.PasswordHash, &u.Name, &u.Surname, &u.Email, &u.RegTime); err != nil {
// 			return nil, models.ErrScanObject.Wrap(err)
// 		}
// 		users = append(users, u)
// 	}
// 	return users, nil
// }

func (s *Storage) GetCourseUsersByRole(ctx context.Context, courseID int64, role models.RoleType) ([]models.User, error) {
	rows, err := s.db.QueryContext(ctx, getCourseUsersByRoleQuery, courseID, role)
	if err != nil {
		return nil, models.ErrDatabaseRequest.Wrap(err)
	}
	defer rows.Close()

	interns := make([]models.User, 0)
	for rows.Next() {
		var u models.User
		err := rows.Scan(&u.UserID, &u.Username, &u.PasswordHash, &u.Name, &u.Surname, &u.Email, &u.RegTime)
		if err != nil {
			return nil, models.ErrScanObject.Wrap(err)
		}
		interns = append(interns, u)
	}

	if err = rows.Err(); err != nil {
		return nil, models.ErrRowsIteration.Wrap(err)
	}

	return interns, nil
}

func (s *Storage) GetCourseCreator(ctx context.Context, courseID int64) (*models.User, error) {
	var u models.User

	if err := s.db.QueryRowContext(ctx, getCourseCreatorQuery, courseID).Scan(
		&u.UserID, &u.Username, &u.PasswordHash, &u.Name, &u.Surname, &u.Email, &u.RegTime,
	); err != nil {
		return nil, models.ErrScanObject.Wrap(err)
	}
	return &u, nil
}

// func (s *Storage) GetUserCoursesByRole(ctx context.Context, userID int64, role models.RoleType) ([]models.Course, error) {
// 	rows, err := s.db.QueryContext(ctx, getUserCoursesByRoleQuery, userID, role)
// 	if err != nil {
// 		return nil, models.ErrDatabaseRequest.Wrap(err)
// 	}
// 	defer rows.Close()
// 	courses := make([]models.Course, 0)
// 	for rows.Next() {
// 		var (
// 			course           models.Course
// 			attachmentsBytes []byte
// 		)
// 		err := rows.Scan(
// 			&course.CourseID,
// 			&course.CreatorID,
// 			&course.Name,
// 			&course.Description,
// 			&attachmentsBytes,
// 			&course.CreationTime,
// 		)
// 		if err != nil {
// 			return nil, models.ErrScanObject.Wrap(err)
// 		}
// 		if len(attachmentsBytes) > 0 {
// 			if err = json.Unmarshal(attachmentsBytes, &course.Attachments); err != nil {
// 				return nil, models.ErrFailedUnmarshalAttachments.Wrap(err)
// 			}
// 		} else {
// 			course.Attachments = make([]models.Attachment, 0)
// 		}
// 		courses = append(courses, course)
// 	}
// 	if err = rows.Err(); err != nil {
// 		return nil, models.ErrRowsIteration.Wrap(err)
// 	}
// 	return courses, nil
// }

// func (s *Storage) GetCreatedCourses(ctx context.Context, userID int64) ([]models.Course, error) {
// 	rows, err := s.db.QueryContext(ctx, getCreatedCoursesQuery, userID)
// 	if err != nil {
// 		return nil, models.ErrDatabaseRequest.Wrap(err)
// 	}
// 	defer rows.Close()
// 	courses := make([]models.Course, 0)
// 	for rows.Next() {
// 		var (
// 			course           models.Course
// 			attachmentsBytes []byte
// 		)
// 		err := rows.Scan(
// 			&course.CourseID,
// 			&course.CreatorID,
// 			&course.Name,
// 			&course.Description,
// 			&attachmentsBytes,
// 			&course.CreationTime,
// 		)
// 		if err != nil {
// 			return nil, models.ErrScanObject.Wrap(err)
// 		}
// 		if len(attachmentsBytes) > 0 {
// 			if err = json.Unmarshal(attachmentsBytes, &course.Attachments); err != nil {
// 				return nil, models.ErrFailedUnmarshalAttachments.Wrap(err)
// 			}
// 		} else {
// 			course.Attachments = make([]models.Attachment, 0)
// 		}
// 		courses = append(courses, course)
// 	}
// 	if err = rows.Err(); err != nil {
// 		return nil, models.ErrRowsIteration.Wrap(err)
// 	}
// 	return courses, nil
// }

func (s *Storage) IsUserOnCourseByRole(ctx context.Context, userID, courseID int64, role models.RoleType) (bool, error) {
	var exists bool

	if err := s.db.QueryRowContext(ctx, isUserOnCourseQuery, courseID, userID, role).Scan(&exists); err != nil {
		return false, models.ErrScanObject.Wrap(err)
	}

	return exists, nil
}

func (s *Storage) AreAllUsersOnCourseByRole(ctx context.Context, internIDs []int64, courseID int64, role models.RoleType) (bool, error) {
	if len(internIDs) == 0 {
		return true, nil
	}

	var count int
	err := s.db.QueryRowContext(ctx, areAllUsersOnCourseByRoleQuery, courseID, role, internIDs).Scan(&count)
	if err != nil {
		return false, models.ErrScanObject.Wrap(err)
	}
	return count == len(internIDs), nil
}

func (s *Storage) GetUserRoleCourse(ctx context.Context, userID, courseID int64) (*models.RoleType, error) {
	var role models.RoleType

	if err := s.db.QueryRowContext(ctx, getUserRoleCourseQuery, userID, courseID).Scan(&role); err != nil {
		return nil, models.ErrScanObject.Wrap(err)
	}

	return &role, nil
}

func (s *Storage) AttachInternsToMentor(ctx context.Context, internIDs []int64, courseID, mentorID int64) error {
	if len(internIDs) == 0 {
		return nil
	}

	if _, err := s.db.ExecContext(ctx, attachInternsToMentorQuery, courseID, internIDs, mentorID); err != nil {
		return models.ErrBadRequest.Wrap(err)
	}
	return nil
}

func (s *Storage) DetachInternssFromMentor(ctx context.Context, courseID, mentorID int64, internIDs []int64) error {
	if len(internIDs) == 0 {
		return nil
	}

	result, err := s.db.ExecContext(ctx, detachInternssFromMentorQuery, courseID, mentorID, internIDs)
	if err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}

	if rows, err := result.RowsAffected(); err != nil {
		return models.ErrRowsAffected.Wrap(err)
	} else if rows == 0 {
		return models.ErrNoChanges
	}
	return nil
}

func (s *Storage) DetachAllInternsFromMentor(ctx context.Context, courseID, mentorID int64) error {
	if _, err := s.db.ExecContext(ctx, detachAllInternsFromMentorQuery, courseID, mentorID); err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}
	return nil
}

func (s *Storage) GetMentorInterns(ctx context.Context, courseID, mentorID int64) ([]models.MentorInternItem, error) {
	rows, err := s.db.QueryContext(ctx, getMentorInternsQuery, courseID, mentorID)
	if err != nil {
		return nil, models.ErrDatabaseRequest.Wrap(err)
	}
	defer rows.Close()

	var interns []models.MentorInternItem
	for rows.Next() {
		var item models.MentorInternItem
		if err := rows.Scan(&item.InternID, &item.InternName, &item.InternSurname); err != nil {
			return nil, models.ErrScanObject.Wrap(err)
		}
		interns = append(interns, item)
	}

	if err = rows.Err(); err != nil {
		return nil, models.ErrRowsIteration.Wrap(err)
	}

	return interns, nil
}

func (s *Storage) AreAllInternsAttachedToMentor(ctx context.Context, courseID, mentorID int64, internIDs []int64) (bool, error) {
	if len(internIDs) == 0 {
		return true, nil
	}

	var count int
	err := s.db.QueryRowContext(ctx, areAllUsersAttachedToMentorQuery, courseID, mentorID, internIDs).Scan(&count)
	if err != nil {
		return false, models.ErrScanObject.Wrap(err)
	}

	return count == len(internIDs), nil
}
