package api

import (
	"encoding/json"
	"intern-flow/internal/models"
	"net/http"
)

func (s *Server) GetInternCoursesHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var getInternCoursesReq models.GetInternCoursesReq
	err := json.NewDecoder(r.Body).Decode(&getInternCoursesReq)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	courses, err := s.engine.GetInternCoursesWithProgress(r.Context(), getInternCoursesReq.SessionToken)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetInternCourses.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetInternCoursesResp{StudyingCourses: courses})
}

func (s *Server) GetMentoringCoursesHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var getMentoringCoursesReq models.GetMentoringCoursesReq
	err := json.NewDecoder(r.Body).Decode(&getMentoringCoursesReq)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	courses, err := s.engine.GetMentoringCoursesWithProgress(r.Context(), getMentoringCoursesReq.SessionToken)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetMentoringCourses.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetMentoringCoursesResp{MentoringCourses: courses})
}

func (s *Server) GetSpectatingCoursesHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var getSpectatingCoursesReq models.GetSpectatingCoursesReq
	err := json.NewDecoder(r.Body).Decode(&getSpectatingCoursesReq)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	courses, err := s.engine.GetSpectatingCoursesWithProgress(r.Context(), getSpectatingCoursesReq.SessionToken)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetSpectatingCourses.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetSpectatingCoursesResp{SpectatingCourses: courses})
}

func (s *Server) GetCreatingCoursesHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var getCreatedCoursesReq models.GetCreatedCoursesReq
	err := json.NewDecoder(r.Body).Decode(&getCreatedCoursesReq)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	courses, err := s.engine.GetCreatedCoursesWithProgress(r.Context(), getCreatedCoursesReq.SessionToken)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetCreatedCourses.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetCreatedCoursesResp{CreatedCourses: courses})
}