package api

import (
	"encoding/json"
	"intern-flow/internal/models"
	"net/http"
)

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
