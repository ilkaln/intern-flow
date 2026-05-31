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

// USER PROFILE

type GetUserProfileReq struct {
	SessionToken  string `json:"session_token"`
	RequestUserID int64  `json:"request_user_id"`
}

type GetUserProfileResp struct {
	RequestUserID int64  `json:"request_user_id"`
	Name          string `json:"name"`
	Surname       string `json:"surname"`
	Username      string `json:"username"`
	Email         string `json:"email"`
}

type UpdateUserProfileReq struct {
	SessionToken string `json:"session_token"`
	NewName      string `json:"new_name"`
	NewSurname   string `json:"new_surname"`
	NewUsername  string `json:"new_username"`
	NewEmail     string `json:"new_email"`
}

type UpdateUserPasswordReq struct {
	SessionToken string `json:"session_token"`
	Password     string `json:"password"`
	NewPassword  string `json:"new_password"`
}

type UpdateUserResp struct {
	Message string `json:"message"`
}

type DeleteUserReq struct {
	SessionToken string `json:"session_token"`
	Password     string `json:"password"`
}

type DeleteUserResp struct {
	Message string `json:"message"`
}

var (
	MessageSucessUpdateUserData string = "Данные пользователя успешно обновлены!"
	MessageSucessDeleteUser     string = "Аккаунт пользователя успешно удален!"
)
