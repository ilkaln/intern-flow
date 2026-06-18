package models

import "time"

type (
	RoleType      string
	RoleTypeAdmin string
)

const (
	RoleTypeIntern    RoleType = "intern"
	RoleTypeMentor    RoleType = "mentor"
	RoleTypeSpectator RoleType = "spectator"

	RoleAdmin RoleTypeAdmin = "admin"
)

type UserRole struct {
	CourseID int64    `json:"course_id"`
	Role     RoleType `json:"role"`
}

type InviteCode struct {
	Code            string    `json:"code"`
	CreatorID       int64     `json:"creator_id"`
	CourseID        int64     `json:"course_id"`
	TargetRole      RoleType  `json:"target_role"`
	ExpiresAt       time.Time `json:"expires_at"`
	ActivationsLeft int       `json:"activations_left"`
}

type MentorInternItem struct {
	InternID      int64  `json:"intern_id"`
	InternName    string `json:"intern_name"`
	InternSurname string `json:"intern_surname"`
}

type RolesStatuses struct {
	IsMentor    bool `json:"is_mentor"`
	IsSpectator bool `json:"is_spectator"`
	IsAdmin     bool `json:"is_admin"`
}
