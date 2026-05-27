package models

import "time"

type GenerateInvCodeReq struct {
	SessionToken     string    `json:"session_token"`
	CourseID         int64     `json:"course_id"`
	Type             RoleType  `json:"type"`
	ExpiresAt        time.Time `json:"expires_at"`
	ActivationsCount int       `json:"activations_count"`
}

type GenerateInvCodeResp struct {
	InviteToken string `json:"invite_token"`
}

type ValidateInvCodeReq struct {
	SessionToken string `json:"session_token"`
	InviteToken  string `json:"invite_token"`
}

type ValidateInvCodeResp struct {
	Message  string   `json:"message"`
	CourseID int64    `json:"course_id,omitempty"`
	Type     RoleType `json:"type,omitempty"`
}

var (
	MessageSucessValidInvCode string = "Код приглашения успешно применен!"
)
