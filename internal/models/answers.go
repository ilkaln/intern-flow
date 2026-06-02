package models

import (
	"encoding/json"
	"time"
)

type AnswerStatus string

const (
	AnsStatusNotStarted   AnswerStatus = "not_started"
	AnsStatusInProgress   AnswerStatus = "in_progress"
	AnsStatusUnderReview  AnswerStatus = "under_review"
	AnsStatusNeedsUpdates AnswerStatus = "needs_updates"
	AnsStatusCompleted    AnswerStatus = "completed"
)

type CorrectAnsStatus string

const (
	IndefiniteAns     CorrectAnsStatus = "indefinite"
	CorrectAns        CorrectAnsStatus = "correct_answer"
	PartiallyWrongAns CorrectAnsStatus = "partially_wrong_answer"
	WrongAns          CorrectAnsStatus = "wrong_answer"
	SentForReview     CorrectAnsStatus = "sent_for_review"
)

type QuizAnswer int
type MultiQuizAnswer []int
type ShortTextAnswer string
type LongTextAnswer struct {
	Text     string  `json:"text"`
	FilesIDs []int64 `json:"file_ids,omitempty"`
}

type TaskHistoryPayload struct {
	Text     string  `json:"text"`
	FilesIDs []int64 `json:"file_ids,omitempty"`
}

// DB ODJECTS

type DBAnswer struct {
	UserID    int64
	TaskID    int64
	CourseID  int64
	Status    AnswerStatus
	IsCorrect CorrectAnsStatus
	GotAnswer []byte
	StartedAt *time.Time
	UpdatedAt time.Time
}

type DBMentorReview struct {
	MentorID    int64
	Status      string
	IsCorrect   CorrectAnsStatus
	CreatedAt   time.Time
	GotResponse []byte
}

type DBHistoryRow struct {
	HistoryID int64
	UserID    int64
	TaskID    int64
	CourseID  int64
	AuthorID  *int64
	Status    AnswerStatus
	IsCorrect CorrectAnsStatus
	GotAnswer []byte
	CreatedAt time.Time
}

// OBJECTS

type AnswerInfo struct {
	UserID    int64            `json:"user_id"`
	Type      TaskType         `json:"task_type"`
	Status    AnswerStatus     `json:"status"`
	IsCorrect CorrectAnsStatus `json:"is_correct"`
	ParsedAns interface{}      `json:"user_answer"`
	TrueAns   interface{}      `json:"true_answer,omitempty"`
	StartedAt *time.Time       `json:"started_at,omitempty"`
	UpdatedAt time.Time        `json:"updated_at"`
}

type ReviewTaskItem struct {
	InternID     int64        `json:"intern_id"`
	InternName   string       `json:"intern_name"`
	InternSurame string       `json:"intern_surname"`
	TaskID       int64        `json:"task_id"`
	TaskName     string       `json:"task_name"`
	Status       AnswerStatus `json:"status"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

type AnswerForReview struct {
	Type      TaskType         `json:"type"`
	Status    AnswerStatus     `json:"status"`
	IsCorrect CorrectAnsStatus `json:"is_correct"`
	ParsedAns interface{}      `json:"user_answer"`
	StartedAt *time.Time       `json:"started_at,omitempty"`
	UpdatedAt time.Time        `json:"updated_at"`
}

type ReviewedTask struct {
	CourseID       int64              `json:"course_id"`
	TaskID         int64              `json:"task_id"`
	InternID       int64              `json:"intern_id"`
	Status         AnswerStatus       `json:"status"`
	IsCorrect      CorrectAnsStatus   `json:"is_correct"`
	MentorResponse TaskHistoryPayload `jsom:"mentor_response"`
}

type MentorReview struct {
	UserID         int64              `json:"user_id"`
	MentorID       int64              `json:"mentor_id"`
	Status         string             `json:"status"`
	IsCorrect      CorrectAnsStatus   `json:"is_correct"`
	CheckedAt      time.Time          `json:"checked_at"`
	MentorResponse TaskHistoryPayload `jsom:"mentor_response"`
}

type HistoryItem struct {
	HistoryID     int64            `json:"history_id"`
	UserID        int64            `json:"user_id"`
	AuthorID      *int64           `json:"author_id,omitempty"`
	IsMentorEntry bool             `json:"is_mentor_entry"`
	Status        AnswerStatus     `json:"status"`
	IsCorrect     CorrectAnsStatus `json:"is_correct"`
	ParsedPayload interface{}      `json:"payload"`
	CreatedAt     time.Time        `json:"created_at"`
}

// API

type SubmitTaskReq struct {
	SessionToken      string          `json:"session_token"`
	CourseID          int64           `json:"course_id"`
	TaskID            int64           `json:"task_id"`
	Type              TaskType        `json:"type"`
	UserAnswerBytes   json.RawMessage `json:"user_answer"`
	AttachingFilesIDs []int64         `json:"attaching_files_ids"`
}

type SubmitTaskResp struct {
	Result CorrectAnsStatus `json:"result"`
}

type BeginTaskReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_id"`
	TaskID       int64  `json:"task_id"`
}

type BeginTaskResp struct {
	TaskData *TaskData `json:"task_data"`
}

type GetLastAnswerReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_id"`
	TaskID       int64  `json:"task_id"`
}

type GetLastAnswerResp struct {
	UserID    int64            `json:"user_id"`
	TaskID    int64            `json:"task_id"`
	Type      TaskType         `json:"task_type"`
	CourseID  int64            `json:"course_id"`
	Status    AnswerStatus     `json:"status"`
	IsCorrect CorrectAnsStatus `json:"is_correct"`
	ParsedAns interface{}      `json:"user_answer"`
	TrueAns   interface{}      `json:"true_answer,omitempty"`
	StartedAt *time.Time       `json:"started_at,omitempty"`
	UpdatedAt time.Time        `json:"updated_at"`
}

type GetTrueAnswerReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_id"`
	TaskID       int64  `json:"task_id"`
}

type GetReviewTasksReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_id"`
}

type GetReviewTasksResp struct {
	Tasks []ReviewTaskItem `json:"tasks"`
}

type GetInternAnswerForReviewReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_id"`
	TaskID       int64  `json:"task_id"`
	InternID     int64  `json:"intern_id"`
}

type GetInternAnswerForReviewResp struct {
	UserID    int64            `json:"user_id"`
	TaskID    int64            `json:"task_id"`
	CourseID  int64            `json:"course_id"`
	Type      TaskType         `json:"type"`
	Status    AnswerStatus     `json:"status"`
	IsCorrect CorrectAnsStatus `json:"is_correct"`
	ParsedAns interface{}      `json:"user_answer"`
	StartedAt *time.Time       `json:"started_at,omitempty"`
	UpdatedAt time.Time        `json:"updated_at"`
}

type ReviewTaskReq struct {
	SessionToken   string             `json:"session_token"`
	CourseID       int64              `json:"course_id"`
	TaskID         int64              `json:"task_id"`
	InternID       int64              `json:"intern_id"`
	Status         AnswerStatus       `json:"status"`
	IsCorrect      CorrectAnsStatus   `json:"is_correct"`
	MentorResponse TaskHistoryPayload `jsom:"mentor_response"`
}

type ReviewTaskResp struct {
	Message string `json:"message"`
}

type GetLastMentorReviewReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_id"`
	TaskID       int64  `json:"task_id"`
}

type GetLastMentorReviewResp struct {
	UserID         int64              `json:"user_id"`
	TaskID         int64              `json:"task_id"`
	CourseID       int64              `json:"course_id"`
	MentorID       int64              `json:"mentor_id"`
	Status         string             `json:"status"`
	IsCorrect      CorrectAnsStatus   `json:"is_correct"`
	CheckedAt      time.Time          `json:"checked_at"`
	MentorResponse TaskHistoryPayload `jsom:"mentor_response"`
}

type GetTaskHistoryReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_ID"`
	TaskID       int64  `json:"task_ID"`
	InternID     int64  `json:"intern_ID"`
}

type GetTaskHistoryResp struct {
	History []HistoryItem `json:"history"`
}

type GetInternHistoryTasksReq struct {
	SessionToken string   `json:"session_token"`
	CourseID     int64    `json:"course_ID"`
	Type         TaskType `json:"type"`
}

type GetMentorHistoryTasksReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_ID"`
	InternID     int64  `json:"intern_ID"`
}

type GetHistoryTasksResp struct {
	TaskIDs []int64 `json:"task_ids"`
}

var (
	MessageSucessSaveReview string = "Проверенный ответ успешно сохранен!"
)
