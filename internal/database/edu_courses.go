package database

import (
	"context"
	"encoding/json"
	"fmt"
	"intern-flow/internal/crypto"
	"intern-flow/internal/models"
	"time"
)

const (
	addCourseQuery string = `
		INSERT INTO courses (course_id, creator_id, name, description, attachments, creation_time)
		VALUES ($1, $2, $3, $4, $5, $6);
	`

	getCourseByIDQuery string = `
		SELECT course_id, creator_id, name, description, attachments, creation_time
		FROM courses
		WHERE course_id = $1;
	`

	updateCourseQuery string = `
		UPDATE courses
		SET name = $2, description = $3, attachments = $4
		WHERE course_id = $1;
	`

	deleteCourseQuery string = `
		DELETE FROM courses
		WHERE course_id = $1;
	`
)

func (s *Storage) AddCourse(ctx context.Context, course *models.Course) error {
	var err error

	course.CourseID, err = crypto.GenerateUniqueID()
	if err != nil {
		return fmt.Errorf("Failed generation ID: %w", err)
	}

	course.CreationTime = time.Now()

	attachmentsJSON := []byte("[]")

	if course.Attachments != nil {
		attachmentsJSON, err = json.Marshal(course.Attachments)
		if err != nil {
			return fmt.Errorf("Failed marshal of attachments: %w", err)
		}
	}

	_, err = s.db.ExecContext(ctx, addCourseQuery,
		course.CourseID,
		course.CreatorID,
		course.Name,
		course.Description,
		attachmentsJSON,
		course.CreationTime,
	)

	if err != nil {
		return fmt.Errorf("Failed request to database: %w", err)
	}

	return nil
}

func (s *Storage) GetCourseByID(ctx context.Context, courseID int64) (*models.Course, error) {
	var (
		course           models.Course
		attachmentsBytes []byte
	)

	err := s.db.QueryRowContext(ctx, getCourseByIDQuery, courseID).Scan(
		&course.CourseID,
		&course.CreatorID,
		&course.Name,
		&course.Description,
		&attachmentsBytes,
		&course.CreationTime,
	)
	if err != nil {
		return nil, fmt.Errorf("Failed request to database: %w", err)
	}

	if len(attachmentsBytes) > 0 {
		if err = json.Unmarshal(attachmentsBytes, &course.Attachments); err != nil {
			return nil, fmt.Errorf("Failed unmarshalinf of attachments: %w", err)
		}
	} else {
		course.Attachments = make([]models.Attachment, 0)
	}

	return &course, nil
}

func (s *Storage) UpdateCourse(ctx context.Context, course *models.Course) error {
	var err error

	attachmentsJSON := []byte("[]")

	if course.Attachments != nil {
		attachmentsJSON, err = json.Marshal(course.Attachments)
		if err != nil {
			return fmt.Errorf("Failed marshaling of attachments: %w", err)
		}
	}

	_, err = s.db.ExecContext(
		ctx,
		updateCourseQuery,
		course.CourseID,
		course.Name,
		course.Description,
		attachmentsJSON,
	)

	if err != nil {
		return fmt.Errorf("Failed request to database: %w", err)
	}

	return nil
}

func (s *Storage) DeleteCourse(ctx context.Context, courseID int64) error {
	_, err := s.db.ExecContext(ctx, deleteCourseQuery, courseID)
	if err != nil {
		return fmt.Errorf("Failed request to database: %w", err)
	}

	return nil
}
