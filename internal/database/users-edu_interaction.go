package database

import (
	"context"
	"encoding/json"
	"fmt"
	"intern-flow/internal/models"
)

const (
	addUserToCourseQuery string = `
		INSERT INTO course_users (course_id, user_id) 
		VALUES ($1, $2) ON CONFLICT DO NOTHING;
	`

	removeUserFromCourseQuery string = `
		DELETE FROM course_users 
		WHERE course_id = $1 AND user_id = $2;
	`

	getCourseUsersQuery string = `
		SELECT u.user_id, u.username, u.password_hash, u.name, u.surname, u.role, u.email, u.registration_time
		FROM users u
		JOIN course_users cu ON u.user_id = cu.user_id
		WHERE cu.course_id = $1
		ORDER BY u.surname, u.name;
	`

	getCourseUsersByRoleQuery string = `
		SELECT u.user_id, u.username, u.password_hash, u.name, u.surname, u.role, u.email, u.registration_time
		FROM users u
		JOIN course_users cu ON u.user_id = cu.user_id
		WHERE cu.course_id = $1 AND u.role = $2
		ORDER BY u.surname, u.name;
	`

	getCourseCreatorQuery string = `
		SELECT u.user_id, u.username, u.password_hash, u.name, u.surname, u.role, u.email, u.registration_time
		FROM users u
		JOIN courses c ON u.user_id = c.creator_id
		WHERE c.course_id = $1;
	`

	getUserCoursesByRoleQuery string = `
		SELECT DISTINCT c.course_id, c.creator_id, c.name, c.description, c.attachments, c.creation_time
		FROM courses c
		LEFT JOIN course_users cu ON c.course_id = cu.course_id
		LEFT JOIN users u ON cu.user_id = u.user_id
		WHERE cu.user_id = $1 AND u.role = $2)
		ORDER BY c.name;
	`
)

func (s *Storage) AddUserToCourse(ctx context.Context, courseID, userID int64) error {
	_, err := s.db.ExecContext(ctx, addUserToCourseQuery, courseID, userID)
	if err != nil {
		return fmt.Errorf("Failed request to database: %w", err)
	}
	return nil
}

func (s *Storage) RemoveUserFromCourse(ctx context.Context, courseID, userID int64) error {
	_, err := s.db.ExecContext(ctx, removeUserFromCourseQuery, courseID, userID)
	if err != nil {
		return fmt.Errorf("Failed request to database: %w", err)
	}
	return nil
}

func (s *Storage) GetCourseUsers(ctx context.Context, courseID int64) ([]models.User, error) {
	rows, err := s.db.QueryContext(ctx, getCourseUsersQuery, courseID)
	if err != nil {
		return nil, fmt.Errorf("Failed request to database: %w", err)
	}
	defer rows.Close()

	users := make([]models.User, 0)
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.UserID, &u.Username, &u.PasswordHash, &u.Name, &u.Surname, &u.Role, &u.Email, &u.RegTime); err != nil {
			return nil, fmt.Errorf("Failed scaning course user: %w", err)
		}
		users = append(users, u)
	}
	return users, nil
}

func (s *Storage) GetCourseUsersByRole(ctx context.Context, courseID int64, role models.RoleType) ([]models.User, error) {
	rows, err := s.db.QueryContext(ctx, getCourseUsersByRoleQuery, courseID, role)
	if err != nil {
		return nil, fmt.Errorf("Failed request to database: %w", err)
	}
	defer rows.Close()

	students := make([]models.User, 0)
	for rows.Next() {
		var u models.User
		err := rows.Scan(&u.UserID, &u.Username, &u.PasswordHash, &u.Name, &u.Surname, &u.Role, &u.Email, &u.RegTime)
		if err != nil {
			return nil, fmt.Errorf("Failed scaning course student: %w", err)
		}
		students = append(students, u)
	}
	return students, nil
}

func (s *Storage) GetCourseCreator(ctx context.Context, courseID int64) (*models.User, error) {
	var u models.User

	if err := s.db.QueryRowContext(ctx, getCourseCreatorQuery, courseID).Scan(
		&u.UserID, &u.Username, &u.PasswordHash, &u.Name, &u.Surname, &u.Role, &u.Email, &u.RegTime,
	); err != nil {
		return nil, fmt.Errorf("Failed request to database: %w", err)
	}
	return &u, nil
}

func (s *Storage) GetUserCoursesByRole(ctx context.Context, userID int64, role models.RoleType) ([]models.Course, error) {
	rows, err := s.db.QueryContext(ctx, getUserCoursesByRoleQuery, userID, role)
	if err != nil {
		return nil, fmt.Errorf("Failed request to database: %w", err)
	}
	defer rows.Close()

	courses := make([]models.Course, 0)

	for rows.Next() {
		var (
			course           models.Course
			attachmentsBytes []byte
		)

		err := rows.Scan(
			&course.CourseID,
			&course.CreatorID,
			&course.Name,
			&course.Description,
			&attachmentsBytes,
			&course.CreationTime,
		)
		if err != nil {
			return nil, fmt.Errorf("Failed scaning course: %w", err)
		}

		if len(attachmentsBytes) > 0 {
			if err = json.Unmarshal(attachmentsBytes, &course.Attachments); err != nil {
				return nil, fmt.Errorf("Failed unmarshal of attachments for course %d: %w", course.CourseID, err)
			}
		} else {
			course.Attachments = make([]models.Attachment, 0)
		}

		courses = append(courses, course)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("Rows iteration error: %w", err)
	}

	return courses, nil
}