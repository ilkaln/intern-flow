package api

import (
	"encoding/json"
	"intern-flow/internal/models"
	"net/http"
)

// 25

// SIMPLE GETTERS FOR CREATED TASKS AND TRACKS

func (s *Server) GetCreatedTasksHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.GetCreatedTasksReq
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	tasks, err := s.engine.GetCreatedTasks(r.Context(), req.SessionToken)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetCreatedTasks.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetCreatedTasksResp{CreatedTasks: tasks})
}

func (s *Server) GetCreatedTracksHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.GetCreatedTracksReq
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	tracks, err := s.engine.GetCreatedTracks(r.Context(), req.SessionToken)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetCreatedTracks.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetCreatedTracksResp{CreatedTracks: tracks})
}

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

// SET / REMOVE USERS ON COURSE

func (s *Server) SetCourseRoleHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.SetUserCourseRoleReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	err := s.engine.SetCourseRole(r.Context(), req.SessionToken, req.CourseID, req.UserID, req.TargetRole)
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

// SET / REMOVE INTERNS TO MENTOR

func (s *Server) AttachInternsToMentorHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.AttachInternsToMentorReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	if err := s.engine.AttachInternsToMentor(r.Context(), req.SessionToken, req.InternIDs, req.CourseID, req.MentorID); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrAttachInternsToMentor.Wrap(err))
		return
	}
	json.NewEncoder(w).Encode(models.AttachInternsToMentorResp{Message: models.MessageSucessAttachInternsToMentor})
}

func (s *Server) AttachInternsToSelfHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.AttachInternsToSelfReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	selfID, err := s.engine.ValidateSession(req.SessionToken)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(models.ErrInactiveSession.Wrap(err))
		return
	}

	if err := s.engine.AttachInternsToMentor(r.Context(), req.SessionToken, req.InternIDs, req.CourseID, selfID); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrAttachInternsToMentor.Wrap(err))
		return
	}
	json.NewEncoder(w).Encode(models.AttachInternsToMentorResp{Message: models.MessageSucessAttachInternsToMentor})
}

func (s *Server) AttachAllInternsToMentorHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.AttachAllInternsToMentorReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	if err := s.engine.AttachAllInternssToMentor(r.Context(), req.SessionToken, req.CourseID, req.MentorID); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrAttachAllInternssToMentor.Wrap(err))
		return
	}
	json.NewEncoder(w).Encode(models.AttachInternsToMentorResp{Message: models.MessageSucessAttachInternsToMentor})
}

func (s *Server) AttachAllInternsToSelfHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.AttachAllInternsToSelfReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	selfID, err := s.engine.ValidateSession(req.SessionToken)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(models.ErrInactiveSession.Wrap(err))
		return
	}

	if err := s.engine.AttachAllInternssToMentor(r.Context(), req.SessionToken, req.CourseID, selfID); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrAttachAllInternssToMentor.Wrap(err))
		return
	}

	json.NewEncoder(w).Encode(models.AttachInternsToMentorResp{Message: models.MessageSucessAttachInternsToMentor})
}

func (s *Server) DetachInternsFromMentorHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.DetachInternsFromMentorReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	if err := s.engine.DetachInternsFromMentor(r.Context(), req.SessionToken, req.InternIDs, req.CourseID, req.MentorID); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrDetachInternsFromMentor.Wrap(err))
		return
	}
	json.NewEncoder(w).Encode(models.DetachInternsFromMentorResp{Message: models.MessageSucessDetachInternsFromMentor})
}

func (s *Server) DetachInternsFromSelfHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.DetachInternsFromSelfReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	selfID, err := s.engine.ValidateSession(req.SessionToken)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(models.ErrInactiveSession.Wrap(err))
		return
	}

	if err := s.engine.DetachInternsFromMentor(r.Context(), req.SessionToken, req.InternIDs, req.CourseID, selfID); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrDetachInternsFromMentor.Wrap(err))
		return
	}

	json.NewEncoder(w).Encode(models.DetachInternsFromMentorResp{Message: models.MessageSucessDetachInternsFromMentor})
}

func (s *Server) DetachAllInternsFromMentorHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.DetachAllInternsFromMentorReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	if err := s.engine.DetachAllInternsFromMentor(r.Context(), req.SessionToken, req.CourseID, req.MentorID); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrDetachAllInternsFromMentor.Wrap(err))
		return
	}

	json.NewEncoder(w).Encode(models.DetachInternsFromMentorResp{Message: models.MessageSucessDetachInternsFromMentor})
}

func (s *Server) DetachAllInternsFromSelfHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.DetachAllInternsFromSelfReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	selfID, err := s.engine.ValidateSession(req.SessionToken)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(models.ErrInactiveSession.Wrap(err))
		return
	}

	if err := s.engine.DetachAllInternsFromMentor(r.Context(), req.SessionToken, req.CourseID, selfID); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrDetachAllInternsFromMentor.Wrap(err))
		return
	}

	json.NewEncoder(w).Encode(models.DetachInternsFromMentorResp{Message: models.MessageSucessDetachInternsFromMentor})
}

func (s *Server) GetMentorInternsHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.GetMentorInternsReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	interns, err := s.engine.GetMentorInterns(r.Context(), req.SessionToken, req.CourseID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetMentorInterns.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetMentorInternsResp{Interns: interns})
}
