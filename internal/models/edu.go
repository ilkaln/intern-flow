package models

import "time"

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
	TaskID       int64        `json:"task_id"`
	CreatorID    int64        `json:"creator_id"`
	Name         string       `json:"name"`
	Description  string       `json:"description"`
	Type         TaskType     `json:"type"`
	Title        string       `json:"title"`
	Content      string       `json:"content"`
	Condition    string       `json:"condition"`
	AnswerData   *QuizOptions `json:"answer_data"`
	Attachments  []Attachment `json:"attachments"`
	CreationTime time.Time    `json:"creation_time"`
}

type Track struct {
	TrackID      int64        `json:"track_id"`
	CreatorID    int64        `json:"creator_id"`
	Name         string       `json:"name"`
	Description  string       `json:"descriprion"`
	Attachments  []Attachment `json:"attachments"`
	CreationTime time.Time    `json:"creation_time"`
}

type Course struct {
	CourseID     int64        `json:"course_id"`
	CreatorID    int64        `json:"creator_id"`
	Name         string       `json:"name"`
	Description  string       `json:"description"`
	Attachments  []Attachment `json:"attachments"`
	CreationTime time.Time    `json:"creation_time"`
}
