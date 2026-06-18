package api

import (
	"encoding/json"
	"intern-flow/internal/models"
	"net/http"
)

// DEVELOPER'S METHODS

func (s *Server) SetAdmin(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.SetAdminReq
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	err = s.engine.SetAdmin(r.Context(), req.Key, req.UserID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrSetAdmin.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.SetAdminResp{Message: models.MessageSucessSetAdmin})
}

func (s *Server) UnsetAdmin(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.SetAdminReq
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	err = s.engine.UnsetAdmin(r.Context(), req.Key, req.UserID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrUnsetAdmin.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.SetAdminResp{Message: models.MessageSucessUnsetAdmin})
}

// SET / REMOVE USERS ON COURSE

func (s *Server) SetCourseRoleHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.SetUserCourseRoleReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	err := s.engine.SetUserCourseRole(r.Context(), req.SessionToken, req.CourseID, req.UserID, req.TargetRole)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrSetRole.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.ChangeCourseRoleResp{Message: models.MessageSucessSetRole})
}

func (s *Server) RemoveCourseRoleHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.RemoveCourseRoleReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	err := s.engine.RemoveCourseRole(r.Context(), req.SessionToken, req.CourseID, req.UserID, req.Role)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrRemoveRole.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.ChangeCourseRoleResp{Message: models.MessageSucessRemoveRole})
}

func (s *Server) BecomeCourseInternHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.BecomeCourseInternReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	if err := s.engine.BecomeCourseIntern(r.Context(), req.SessionToken, req.CourseID); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBecomeIntern.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.BecomeCourseInternResp{Message: models.MessageSucessSetRole})
}

func (s *Server) LeaveCourseRoleHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.LeaveCourseRoleReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	err := s.engine.LeaveCourseRole(r.Context(), req.SessionToken, req.CourseID, req.Role)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrLeaveCourseRole.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.ChangeCourseRoleResp{Message: models.MessageSucessRemoveRole})
}

// ROLE STATUS

func (s *Server) GetRolesStatusHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.GetRolesStatusesReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	roles, err := s.engine.GetRolesStatuses(r.Context(), req.SessionToken)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetRolesStatus.Wrap(err))
		return
	}

	res := models.GetRolesStatusesResp{
		IsMentor:    roles.IsMentor,
		IsSpectator: roles.IsSpectator,
		IsAdmin:     roles.IsAdmin,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}
