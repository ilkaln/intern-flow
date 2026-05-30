package database

import (
	"context"
	"encoding/json"
	"intern-flow/internal/models"
	"time"
)

const (
	addTaskQuery string = `
		INSERT INTO tasks (task_id, creator_id, name, description, type, time_limit, title, content, condition, answer_data, attachments, creation_time)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12);
	`

	getTaskByIDQuery string = `
		SELECT task_id, creator_id, name, description, type, time_limit, title, content, condition, answer_data, attachments, creation_time
		FROM tasks
		WHERE task_id = $1;
	`

	getTasksByTrackIDQuery string = `
		SELECT t.task_id, t.creator_id, t.name, t.description, t.type, t.time_limit, t.title, t.content, t.condition, t.answer_data, t.attachments, t.creation_time
		FROM tracks_tasks tt
		INNER JOIN tasks t ON tt.task_id = t.task_id
		WHERE tt.track_id = $1;
	`

	updateTaskQuery string = `
        UPDATE tasks
        SET name = $2, description = $3, type = $4, time_limit = $5, title = $6, content = $7, condition = $8, answer_data = $9, attachments = $10
        WHERE task_id = $1;
    `

	deleteTaskQuery string = `
        DELETE FROM tasks
        WHERE task_id = $1;
    `
)

func (s *Storage) AddTask(ctx context.Context, task *models.Task) error {
	var err error
	var answerDataJSON []byte
	attachmentsJSON := []byte("[]")

	if task.AnswerData != nil {
		answerDataJSON, err = json.Marshal(task.AnswerData)
		if err != nil {
			return models.ErrFailedMarshalAnswerData.Wrap(err)
		}
	}

	if task.Attachments != nil {
		attachmentsJSON, err = json.Marshal(task.Attachments)
		if err != nil {
			return models.ErrFailedMarshalAttachments.Wrap(err)
		}
	}

	_, err = s.db.ExecContext(ctx, addTaskQuery,
		task.TaskID,
		task.CreatorID,
		task.Name,
		task.Description,
		task.Type,
		task.TimeLimit.Nanoseconds(),
		task.Title,
		task.Content,
		task.Condition,
		answerDataJSON,
		attachmentsJSON,
		task.CreationTime,
	)

	if err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}

	return nil
}

func (s *Storage) GetTaskByID(ctx context.Context, taskID int64) (*models.Task, error) {
	var (
		task             models.Task
		limitNanoseconds int64
		answerDataBytes  []byte
		attachmentsBytes []byte
	)

	err := s.db.QueryRowContext(ctx, getTaskByIDQuery, taskID).Scan(
		&task.TaskID,
		&task.CreatorID,
		&task.Name,
		&task.Description,
		&task.Type,
		&limitNanoseconds,
		&task.Title,
		&task.Content,
		&task.Condition,
		&answerDataBytes,
		&attachmentsBytes,
		&task.CreationTime,
	)
	if err != nil {
		return nil, models.ErrScanObject.Wrap(err)
	}

	task.TimeLimit = time.Duration(limitNanoseconds)

	if len(answerDataBytes) > 0 {
		task.AnswerData = &models.QuizOptions{}
		if err = json.Unmarshal(answerDataBytes, task.AnswerData); err != nil {
			return nil, models.ErrFailedUnmarshalAnswerData.Wrap(err)
		}
	}

	if len(attachmentsBytes) > 0 {
		if err = json.Unmarshal(attachmentsBytes, &task.Attachments); err != nil {
			return nil, models.ErrFailedUnmarshalAttachments.Wrap(err)
		}
	} else {
		task.Attachments = make([]models.Attachment, 0)
	}

	return &task, nil
}

func (s *Storage) GetTasksByTrackID(ctx context.Context, trackID int64) ([]models.Task, error) {

	rows, err := s.db.QueryContext(ctx, getTasksByTrackIDQuery, trackID)
	if err != nil {
		return nil, models.ErrDatabaseRequest.Wrap(err)
	}
	defer rows.Close()

	tasks := make([]models.Task, 0)

	for rows.Next() {
		var (
			task             models.Task
			limitNanoseconds int64
			answerDataBytes  []byte
			attachmentsBytes []byte
		)

		err := rows.Scan(
			&task.TaskID,
			&task.CreatorID,
			&task.Name,
			&task.Description,
			&task.Type,
			&limitNanoseconds,
			&task.Title,
			&task.Content,
			&task.Condition,
			&answerDataBytes,
			&attachmentsBytes,
			&task.CreationTime,
		)
		if err != nil {
			return nil, models.ErrScanObject.Wrap(err)
		}

		task.TimeLimit = time.Duration(limitNanoseconds)

		if len(answerDataBytes) > 0 {
			task.AnswerData = &models.QuizOptions{}
			if err = json.Unmarshal(answerDataBytes, task.AnswerData); err != nil {
				return nil, models.ErrFailedUnmarshalAnswerData.Wrap(err)
			}
		}

		if len(attachmentsBytes) > 0 {
			if err = json.Unmarshal(attachmentsBytes, &task.Attachments); err != nil {
				return nil, models.ErrFailedUnmarshalAttachments.Wrap(err)
			}
		} else {
			task.Attachments = make([]models.Attachment, 0)
		}

		tasks = append(tasks, task)
	}

	if err = rows.Err(); err != nil {
		return nil, models.ErrRowsIteration.Wrap(err)
	}

	return tasks, nil
}

func (s *Storage) UpdateTask(ctx context.Context, task *models.Task) error {

	var (
		err            error
		answerDataJSON []byte
	)

	attachmentsJSON := []byte("[]")

	if task.AnswerData != nil {
		bytes, err := json.Marshal(task.AnswerData)
		if err != nil {
			return models.ErrFailedMarshalAnswerData.Wrap(err)
		}
		answerDataJSON = bytes
	}

	if task.Attachments != nil {
		attachmentsJSON, err = json.Marshal(task.Attachments)
		if err != nil {
			return models.ErrFailedMarshalAttachments.Wrap(err)
		}
	}

	_, err = s.db.ExecContext(
		ctx,
		updateTaskQuery,
		task.TaskID,
		task.Name,
		task.Description,
		task.Type,
		task.TimeLimit.Nanoseconds(),
		task.Title,
		task.Content,
		task.Condition,
		answerDataJSON,
		attachmentsJSON,
	)

	if err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}

	return nil
}

func (s *Storage) DeleteTask(ctx context.Context, taskID int64) error {
	_, err := s.db.ExecContext(ctx, deleteTaskQuery, taskID)
	if err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}

	return nil
}
