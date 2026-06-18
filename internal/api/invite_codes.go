package api

import (
	"encoding/json"
	"intern-flow/internal/models"
	"net/http"
)

func (s *Server) InviteCodeGenerationHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var genInvCodeReq models.GenerateInvCodeReq
	err := json.NewDecoder(r.Body).Decode(&genInvCodeReq)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	inviteCode := models.InviteCode{
		CourseID:        genInvCodeReq.CourseID,
		TargetRole:      genInvCodeReq.Type,
		ExpiresAt:       genInvCodeReq.ExpiresAt,
		ActivationsLeft: genInvCodeReq.ActivationsCount,
	}

	err = s.engine.CreateInvite(r.Context(), genInvCodeReq.SessionToken, &inviteCode)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrFailedCreation.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.GenerateInvCodeResp{InviteToken: inviteCode.Code})
}

func (s *Server) InviteCodeValidationHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var valInvCodeReq models.ValidateInvCodeReq
	err := json.NewDecoder(r.Body).Decode(&valInvCodeReq)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	inviteCode, err := s.engine.ActivateInvite(r.Context(), valInvCodeReq.SessionToken, valInvCodeReq.InviteToken)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrFaledValidation.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.ValidateInvCodeResp{
		Message:  models.MessageSucessValidInvCode,
		CourseID: inviteCode.CourseID,
		Type:     inviteCode.TargetRole,
	})
}

func (s *Server) GetUserInviteCodesHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var getUserInviteCodesReq models.GetUserInviteCodesReq
	if err := json.NewDecoder(r.Body).Decode(&getUserInviteCodesReq); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	inviteCodes, err := s.engine.GetCreatedInviteCodes(r.Context(), getUserInviteCodesReq.SessionToken)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetUserInviteCodes.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetInviteCodesResp{InviteCodes: inviteCodes})
}

func (s *Server) GetCourseInviteCodesHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var getCourseInviteCodesReq models.GetCourseInviteCodesReq
	if err := json.NewDecoder(r.Body).Decode(&getCourseInviteCodesReq); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	inviteCodes, err := s.engine.GetCourseInviteCodes(r.Context(), getCourseInviteCodesReq.SessionToken, getCourseInviteCodesReq.CourseID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetCourseInviteCodes.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetInviteCodesResp{InviteCodes: inviteCodes})
}

func (s *Server) DeleteInviteCodeHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var deleteInviteCodeReq models.DeleteInviteCodeReq
	if err := json.NewDecoder(r.Body).Decode(&deleteInviteCodeReq); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	err := s.engine.DeleteInviteCode(r.Context(), deleteInviteCodeReq.SessionToken, deleteInviteCodeReq.InviteCode)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrDeleteInviteCode.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.DeleteInviteCodeResp{Message: models.MessageSucessDeleteInvCode})
}
