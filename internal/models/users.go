package models

import "time"

type RoleType string

const (
	RoleTypeAdmin     RoleType = "admin"
	RoleTypeMentor    RoleType = "mentor"
	RoleTypeSpectator RoleType = "spectator"
	RoleTypeIntern    RoleType = "intern"
)

type UserRole struct {
	CourseID int64    `json:"course_id"`
	Role     RoleType `json:"role"`
}

type User struct {
	UserID       int64  `json:"user_id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
	Name         string `json:"name"`
	Surname      string `json:"surname"`
	Role         UserRole
	Email        string    `json:"email"`
	RegTime      time.Time `json:"registration_time"`
}

type InviteCode struct {
	Code            string    `json:"code"`
	CreatorID       int64     `json:"creator_id"`
	CourseID        int64     `json:"course_id"`
	TargetRole      RoleType  `json:"target_role"`
	ExpiresAt       time.Time `json:"expires_at"`
	ActivationsLeft int       `json:"activations_left"`
}
