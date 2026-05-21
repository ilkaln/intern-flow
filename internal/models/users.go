package models

import "time"

type RoleType string

const (
	RoleTypeAdmin     RoleType = "admin"
	RoleTypeMentor    RoleType = "mentor"
	RoleTypeSpectator RoleType = "spectator"
	RoleTypeIntern    RoleType = "intern"
)

type User struct {
	UserID       int64     `json:"user_id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	Name         string    `json:"name"`
	Surname      string    `json:"surname"`
	Role         RoleType  `json:"role"`
	Email        string    `json:"email"`
	RegTime      time.Time `json:"registration_time"`
}
