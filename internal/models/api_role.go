package models

type SetAdminReq struct {
	Key    string `json:"key"`
	UserID int64  `json:"user_id"`
}

type SetAdminResp struct {
	Message string `json:"message"`
}

type GetRolesStatusesReq struct {
	SessionToken string `json:"session_token"`
}

type GetRolesStatusesResp struct {
	IsMentor    bool `json:"is_mentor"`
	IsSpectator bool `json:"is_spectator"`
	IsAdmin     bool `json:"is_admin"`
}

var (
	MessageSucessSetAdmin   string = "Админ назначен успешно!"
	MessageSucessUnsetAdmin string = "Админ успешно лешен звания!"
)
