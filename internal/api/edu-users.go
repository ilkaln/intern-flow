package api

import (
	"encoding/json"
	"intern-flow/internal/models"
	"net/http"
)

// FOR USER ABOUT EDU
// INTERN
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

func (s *Server) GetInternCourseTracksHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var getInternCourseTracksReq models.GetInternCourseTracksReq
	err := json.NewDecoder(r.Body).Decode(&getInternCourseTracksReq)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	tracks, err := s.engine.GetInternCourseTracksWithProgress(r.Context(), getInternCourseTracksReq.SessionToken, getInternCourseTracksReq.CourseID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetInternCourseTracks.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetInternCourseTracksResp{CourseID: getInternCourseTracksReq.CourseID, Tracks: tracks})
}

func (s *Server) GetInternTrackTasksHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var getInternTrackTasksReq models.GetInternTrackTasksReq
	err := json.NewDecoder(r.Body).Decode(&getInternTrackTasksReq)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	tasks, err := s.engine.GetInternTrackTasksWithProgress(
		r.Context(),
		getInternTrackTasksReq.SessionToken,
		getInternTrackTasksReq.CourseID,
		getInternTrackTasksReq.TrackID,
	)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetInternTrackTasks.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetInternTrackTasksResp{
		CourseID: getInternTrackTasksReq.CourseID,
		TrackID:  getInternTrackTasksReq.TrackID,
		Tasks:    tasks,
	})
}

// MENTOR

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

// SPECTATOR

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

// CREATOR (ADMIN)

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

// ABOUT EDU STATISTICS

func (s *Server) GetCourseTracksStatsHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var getCourseTracksStatsReq models.GetCourseTracksStatsReq
	err := json.NewDecoder(r.Body).Decode(&getCourseTracksStatsReq)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	tracks, err := s.engine.GetCourseTracksStatsWithProgress(r.Context(), getCourseTracksStatsReq.SessionToken, getCourseTracksStatsReq.CourseID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetCourseTracksStats.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetCourseTracksStatsResp{CourseID: getCourseTracksStatsReq.CourseID, Tracks: tracks})
}

func (s *Server) GetTrackTasksStatsHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var getTrackTasksStatsReq models.GetTrackTasksStatsReq
	err := json.NewDecoder(r.Body).Decode(&getTrackTasksStatsReq)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	tasks, err := s.engine.GetTrackTasksStatsWithProgress(
		r.Context(),
		getTrackTasksStatsReq.SessionToken,
		getTrackTasksStatsReq.CourseID,
		getTrackTasksStatsReq.TrackID,
	)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetTrackTasksStats.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetTrackTasksStatsResp{
		CourseID: getTrackTasksStatsReq.CourseID,
		TrackID:  getTrackTasksStatsReq.TrackID,
		Tasks:    tasks,
	})
}


// FOR USERS ABOUT USERS
// GET USERS ON COURSE
func (s *Server) GetCourseInternsHeandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var getCourseInternsReq models.GetCourseUsersReq
	err := json.NewDecoder(r.Body).Decode(&getCourseInternsReq)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	users, err := s.engine.GetCourseUsersByRole(r.Context(), getCourseInternsReq.SessionToken, getCourseInternsReq.CourseID, models.RoleTypeIntern)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetCourseInterns.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetCourseInternsResp{CourseID: getCourseInternsReq.CourseID, Users: users})
}

func (s *Server) GetCourseMentorsHeandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var getCourseMentorsReq models.GetCourseUsersReq
	err := json.NewDecoder(r.Body).Decode(&getCourseMentorsReq)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	mentors, err := s.engine.GetCourseUsersByRole(r.Context(), getCourseMentorsReq.SessionToken, getCourseMentorsReq.CourseID, models.RoleTypeMentor)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetCourseMentors.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetCourseMentorsResp{CourseID: getCourseMentorsReq.CourseID, Mentors: mentors})
}

func (s *Server) GetCourseSpectatorsHeandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var getCourseSpectatorsReq models.GetCourseUsersReq
	err := json.NewDecoder(r.Body).Decode(&getCourseSpectatorsReq)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	spectators, err := s.engine.GetCourseUsersByRole(r.Context(), getCourseSpectatorsReq.SessionToken, getCourseSpectatorsReq.CourseID, models.RoleTypeSpectator)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetCourseSpectators.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetCourseSpectatorsResp{CourseID: getCourseSpectatorsReq.CourseID, Spectators: spectators})
}

// SET USERS ON COURSE
