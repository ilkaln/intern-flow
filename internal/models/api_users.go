package models

type RegUserReq struct {
	Name     string `json:"name"`
	Surname  string `json:"surname"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegUserResp struct {
	Message string `json:"message"`
}

type LoginUserReq struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}

type LoginUserResp struct {
	SessionToken string `json:"session_token"`
}

type GetMyUserIDReq struct {
	SessionToken string `json:"session_token"`
}

type GetMyUserIDResp struct {
	UserID int64 `json:"user_id"`
}

var (
	RespSuccessReg = &RegUserResp{
		Message: "Пользователь успешно зарегистрирован!",
	}
)
