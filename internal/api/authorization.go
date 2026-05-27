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

// РАЗОБРАЛИСЬ С ИСПОЛЬЗОВАНИЕМ ОШИБОК, В REG ИДЕЛ. ДАЛЕЕ ДОПИСАТЬ ХЕНДЛЕР LOGIN. ДАЛЕЕ ПРОДОЛЖАТЬ ПИСАТЬ ХЕНДЛЕРЫ.....
// ПОЗЖЕ ЗАНЯТЬСЯ ИСПРАВЛЕНИЕМ И УНИФИКАЦИЕЙ ВСЕХ ОШИБОК В ПРОЕКТЕ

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

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.LoginUserResp{SessionToken: token})
}