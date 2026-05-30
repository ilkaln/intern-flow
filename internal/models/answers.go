package models

import (
	"encoding/json"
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
