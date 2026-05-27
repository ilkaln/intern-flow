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