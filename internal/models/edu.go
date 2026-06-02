package models

import (
	"database/sql"
	"time"
)

type TaskType string

const (
	TaskTypeQuiz        TaskType = "quiz"
	TaskTypeMultiQuiz   TaskType = "multiquiz"
	TaskTypeShortAnswer TaskType = "shortanswer"
	TaskTypeLongAnswer  TaskType = "longanswer"
)

type QuizOptions struct {
	Variants    []string `json:"variants"`
	CorrectIdxs []int    `json:"correct_indexes,omitempty"`
	CorrectStr  string   `json:"correct_string,omitempty"`
}

type Attachment struct {
	FileID   int64  `json:"file_id"`
	FileName string `json:"file_name"`
}

type Task struct {
	TaskID      int64         `json:"task_id"`
	CreatorID   int64         `json:"creator_id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Type        TaskType      `json:"type"`
	TimeLimit   time.Duration `json:"time_limit"`

	Title        string       `json:"title"`
	Content      string       `json:"content"`
	Condition    string       `json:"condition"`
	AnswerData   *QuizOptions `json:"answer_data"`
	Attachments  []Attachment `json:"attachments"`
	CreationTime time.Time    `json:"creation_time"`
}

type TaskInfo struct {
	TaskID       int64         `json:"task_id"`
	CreatorID    int64         `json:"creator_id"`
	Name         string        `json:"name"`
	Description  string        `json:"description"`
	Type         TaskType      `json:"type"`
	TimeLimit    time.Duration `json:"time_limit"`
	CreationTime time.Time     `json:"creation_time"`
}

type TaskData struct {
	TaskID      int64         `json:"task_id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Type        TaskType      `json:"type"`
	TimeLimit   time.Duration `json:"time_limit"`
	BeginAt     time.Time     `json:"begin_at"`
	Title       string        `json:"title"`
	Content     string        `json:"content"`
	Condition   string        `json:"condition"`
	Variants    []string      `json:"variants"`
	Attachments []Attachment  `json:"attachments"`
}

type TaskState struct {
	Status    AnswerStatus
	StartedAt sql.NullTime
	UpdatedAt time.Time
	Deadline  sql.NullTime
}

type Track struct {
	TrackID      int64        `json:"track_id"`
	CreatorID    int64        `json:"creator_id"`
	Name         string       `json:"name"`
	Description  string       `json:"descriprion"`
	Attachments  []Attachment `json:"attachments"`
	CreationTime time.Time    `json:"creation_time"`
}

type TrackInfo struct {
	TrackID      int64     `json:"track_id"`
	CreatorID    int64     `json:"creator_id"`
	Name         string    `json:"name"`
	Description  string    `json:"descriprion"`
	CreationTime time.Time `json:"creation_time"`
}

type Course struct {
	CourseID     int64        `json:"course_id"`
	CreatorID    int64        `json:"creator_id"`
	Name         string       `json:"name"`
	Description  string       `json:"description"`
	Attachments  []Attachment `json:"attachments"`
	CreationTime time.Time    `json:"creation_time"`
}

// WITH STATS

type TaskStatsProgress struct {
	TaskID                 int64         `json:"task_id"`
	Name                   string        `json:"name"`
	Description            string        `json:"description"`
	Type                   TaskType      `json:"type"`
	TimeLimit              time.Duration `json:"time_limit"`
	Deadline               time.Time     `json:"deadline"`
	TaskPercentageProgress float64       `json:"task_percentage_progress"`
}

type TrackStatsProgress struct {
	TrackID                 int64   `json:"track_id"`
	Title                   string  `json:"title"`
	ShortDescription        string  `json:"short_description"`
	TrackPercentageProgress float64 `json:"track_percentage_progress"`
}

type InternCourseProgress struct {
	CourseID                   int64   `json:"course_id"`
	Title                      string  `json:"title"`
	ShortDescription           string  `json:"short_description"`
	PersonalPercentageProgress float64 `json:"personal_percentage_progress"`
}

type TaskProgress struct {
	TaskID             int64         `json:"task_id"`
	Name               string        `json:"name"`
	Description        string        `json:"description"`
	Type               TaskType      `json:"type"`
	TimeLimit          time.Duration `json:"time_limit"`
	Deadline           time.Time     `json:"deadline"`
	PersonalTaskStatus string        `json:"personal_task_status"`
}

type TrackProgress struct {
	TrackID                    int64   `json:"track_id"`
	Title                      string  `json:"title"`
	ShortDescription           string  `json:"short_description"`
	PersonalPercentageProgress float64 `json:"personal_percentage_progress"`
}

type CourseProgress struct {
	CourseID                 int64   `json:"course_id"`
	Title                    string  `json:"title"`
	ShortDescription         string  `json:"short_description"`
	CoursePercentageProgress float64 `json:"course_percentage_progress"`
}

// DEADLINES

type TaskDeadline struct {
	TaskID   int64     `json:"task_id"`
	Deadline time.Time `json:"deadline"`
}
