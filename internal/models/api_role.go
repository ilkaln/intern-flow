package models

type SetAdminReq struct {
	Key    string `json:"key"`
	UserID int64  `json:"user_id"`
}

type SetAdminResp struct {
	Message string `json:"message"`
}

var MessageSucessSetAdmin string = "Админ назначен успешно!"
