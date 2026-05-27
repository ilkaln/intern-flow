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

var (
	RespSuccessReg = &RegUserResp{
		Message: "Пользователь успешно зарегистрирован!",
	}
)
