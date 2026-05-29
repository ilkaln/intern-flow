package api

import (
	"encoding/json"
	"intern-flow/internal/models"
	"net/http"
)

func (s *Server) RegisterHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var regReq models.RegUserReq
	err := json.NewDecoder(r.Body).Decode(&regReq)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	user := models.User{
		Name:     regReq.Name,
		Surname:  regReq.Surname,
		Username: regReq.Username,
		Email:    regReq.Email,
	}

	err = s.engine.Register(r.Context(), &user, regReq.Password)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrFailedReg.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.RespSuccessReg)
}

func (s *Server) LoginHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var loginReq models.LoginUserReq
	err := json.NewDecoder(r.Body).Decode(&loginReq)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	token, err := s.engine.Login(r.Context(), loginReq.Identifier, loginReq.Password)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrFailedLog.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.LoginUserResp{SessionToken: token})
}

func (s *Server) GetMyUserIDHeandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var getMyUserIDReq models.GetMyUserIDReq
	err := json.NewDecoder(r.Body).Decode(&getMyUserIDReq)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	userID, err := s.engine.GetMyUserID(r.Context(), getMyUserIDReq.SessionToken)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetMyUserID.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetMyUserIDResp{UserID: userID})
}

func (s *Server) GetUserProfileHeandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var getUserProfileReq models.GetUserProfileReq
	err := json.NewDecoder(r.Body).Decode(&getUserProfileReq)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	user, err := s.engine.GetUserProfile(r.Context(), getUserProfileReq.SessionToken, getUserProfileReq.RequestUserID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetUserProfile.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetUserProfileResp{
		RequestUserID: user.UserID,
		Name:          user.Name,
		Surname:       user.Surname,
		Username:      user.Username,
		Email:         user.Email,
	})
}

func (s *Server) UpdateUserProfileHeandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var updateUserProfileReq models.UpdateUserProfileReq
	err := json.NewDecoder(r.Body).Decode(&updateUserProfileReq)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	new_user := models.User{
		Name:     updateUserProfileReq.NewName,
		Surname:  updateUserProfileReq.NewSurname,
		Username: updateUserProfileReq.NewUsername,
		Email:    updateUserProfileReq.NewEmail,
	}

	err = s.engine.UpdateUserProfile(r.Context(), updateUserProfileReq.SessionToken, &new_user)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrUpdateUserProfile.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.UpdateUserResp{Message: models.MessageSucessUpdateUserData})
}

func (s *Server) UpdateUserPasswordHeandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var updateUserPassword models.UpdateUserPasswordReq
	err := json.NewDecoder(r.Body).Decode(&updateUserPassword)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	err = s.engine.UpdateUserPassword(r.Context(), updateUserPassword.SessionToken, updateUserPassword.Password, updateUserPassword.NewPassword)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrUpdateUserPassword.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.UpdateUserResp{Message: models.MessageSucessUpdateUserData})
}

func (s *Server) DeleteUserHeandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var deleteUserReq models.DeleteUserReq
	err := json.NewDecoder(r.Body).Decode(&deleteUserReq)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	err = s.engine.DeleteUser(r.Context(), deleteUserReq.SessionToken, deleteUserReq.Password)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrDeleteUser.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.DeleteUserResp{Message: models.MessageSucessDeleteUser})
}
