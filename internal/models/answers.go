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
	Indefinite        CorrectAnsStatus = "indifinite"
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

// type Task struct {
// 	TaskID       int64        `json:"task_id"`
// 	CreatorID    int64        `json:"creator_id"`
// 	Name         string       `json:"name"`
// 	Description  string       `json:"description"`
// 	Type         TaskType     `json:"type"`
// 	Title        string       `json:"title"`
// 	Content      string       `json:"content"`
// 	Condition    string       `json:"condition"`
// 	AnswerData   *QuizOptions `json:"answer_data"`
// 	Attachments  []Attachment `json:"attachments"`
// 	CreationTime time.Time    `json:"creation_time"`
// }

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

// Историческая запись для логирования (payload)
type TaskHistoryPayload struct {
	Answer     interface{} `json:"answer"`
	Files      []string    `json:"files,omitempty"`
	CheckedAt  time.Time   `json:"checked_at"`
	AutoPassed bool        `json:"auto_passed"`
}

// Кастомные ошибки строго по ТЗ
var (
	ErrUserNotEnrolled = &AppError{
		Code:    "user_not_enrolled_in_course",
		Message: "Пользователь не прикреплен к курсу",
	}
	ErrProcessingAnswer = &AppError{
		Code:    "failed_processing_and_saving_data",
		Message: "Ошибка обработки и сохранения данных",
	}
)
