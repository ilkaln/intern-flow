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
	IndefiniteAns     CorrectAnsStatus = "indifinite"
	CorrectAns        CorrectAnsStatus = "correct_answer"
	PartiallyWrongAns CorrectAnsStatus = "partially_wrong_answer"
	WrongAns          CorrectAnsStatus = "wrong_answer"
	SentForReview     CorrectAnsStatus = "sent_for_review"
)

type QuizAnswer int
type MultiQuizAnswer []int
type ShortTextAnswer string
type LongTextAnswer struct {
	Text     string
	FilesIDs []int64
}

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

// API

type SubmitTaskReq struct {
	SessionToken      string          `json:"session_token"`
	CourseID          int64           `json:"course_ID"`
	TaskID            int64           `json:"task_ID"`
	Type              TaskType        `json:"type"`
	UserAnswerBytes   json.RawMessage `json:"user_answer"`
	AttachingFilesIDs []int64         `json:"attaching_files_IDs"`
}

type SubmitTaskResp struct {
	Result CorrectAnsStatus `json:"result"`
}

type BeginTaskReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_ID"`
	TaskID       int64  `json:"task_ID"`
}

type BeginTaskResp struct {
	TaskData *TaskData `json:"task_data"`
}

type GetLastAnswerReq struct {
	SessionToken string `json:"session_token"`
	CourseID     int64  `json:"course_ID"`
	TaskID       int64  `json:"task_ID"`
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
	CourseID     int64  `json:"course_ID"`
	TaskID       int64  `json:"task_ID"`
}
