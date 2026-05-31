package api

import (
	"encoding/json"
	"intern-flow/internal/models"
	"net/http"
)

// 10

func (s *Server) BeginTaskAnswerHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.BeginTaskReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	taskData, err := s.engine.BeginTaskAnswer(r.Context(), req.SessionToken, req.CourseID, req.TaskID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrSaveBeginTask.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.BeginTaskResp{TaskData: taskData})
}

func (s *Server) SubmitTaskAnswerHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.SubmitTaskReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	var userAnswer interface{}

	switch req.Type {
	case models.TaskTypeQuiz:
		var ans models.QuizAnswer
		if err := json.Unmarshal(req.UserAnswerBytes, &ans); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(models.ErrFailedUnmarshal.Wrap(err), "invalid quiz format"))
			return
		}
		userAnswer = ans

	case models.TaskTypeMultiQuiz:
		var ans models.MultiQuizAnswer
		if err := json.Unmarshal(req.UserAnswerBytes, &ans); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(models.ErrFailedUnmarshal.Wrap(err), "invalid multiquiz format"))
			return
		}
		userAnswer = ans

	case models.TaskTypeShortAnswer:
		var ans models.ShortTextAnswer
		if err := json.Unmarshal(req.UserAnswerBytes, &ans); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(models.ErrFailedUnmarshal.Wrap(err), "invalid short_ans format"))
			return
		}
		userAnswer = ans

	case models.TaskTypeLongAnswer:
		var ans models.LongTextAnswer
		if err := json.Unmarshal(req.UserAnswerBytes, &ans); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(models.ErrFailedUnmarshal.Wrap(err), "invalid long_ans format"))
			return
		}
		userAnswer = ans

	default:
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.WrapWithComment(nil, "unknown task type"))
		return
	}

	result, err := s.engine.SubmitTaskAnswer(r.Context(), req.SessionToken, req.CourseID, req.TaskID, req.Type, userAnswer, req.AttachingFilesIDs)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrSubmitTaskAnswer.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.SubmitTaskResp{Result: result})
}

func (s *Server) GetLastTaskAnswerHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.GetLastAnswerReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	ansInfo, err := s.engine.GetLastTaskAnswer(r.Context(), req.SessionToken, req.CourseID, req.TaskID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetLastAnswer.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetLastAnswerResp{
		UserID:    ansInfo.UserID,
		TaskID:    req.TaskID,
		CourseID:  req.CourseID,
		Type:      ansInfo.Type,
		Status:    ansInfo.Status,
		IsCorrect: ansInfo.IsCorrect,
		ParsedAns: ansInfo.ParsedAns,
		TrueAns:   ansInfo.TrueAns,
		StartedAt: ansInfo.StartedAt,
		UpdatedAt: ansInfo.UpdatedAt,
	})
}

func (s *Server) GetTasksForReviewHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.GetReviewTasksReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	items, err := s.engine.GetTasksForReview(r.Context(), req.SessionToken, req.CourseID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetMentorTasksForReview.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetReviewTasksResp{Tasks: items})
}

func (s *Server) GetInternAnswerForReviewHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.GetInternAnswerForReviewReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	ans, err := s.engine.GetInternAnswerForReview(r.Context(), req.SessionToken, req.CourseID, req.TaskID, req.InternID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetInternAnswerForReview.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetInternAnswerForReviewResp{
		UserID:    req.InternID,
		TaskID:    req.TaskID,
		CourseID:  req.CourseID,
		Type:      ans.Type,
		Status:    ans.Status,
		IsCorrect: ans.IsCorrect,
		ParsedAns: ans.ParsedAns,
		StartedAt: ans.StartedAt,
		UpdatedAt: ans.UpdatedAt,
	})
}

func (s *Server) ReviewTaskHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.ReviewTaskReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	reviewedTasl := models.ReviewedTask{
		CourseID:       req.CourseID,
		TaskID:         req.TaskID,
		InternID:       req.InternID,
		Status:         req.Status,
		IsCorrect:      req.IsCorrect,
		MentorResponse: req.MentorResponse,
	}

	if err := s.engine.SaveMentorReview(r.Context(), req.SessionToken, reviewedTasl); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrSaveMentorReview.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.ReviewTaskResp{Message: models.MessageSucessSaveReview})
}

func (s *Server) GetLastMentorReviewHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.GetLastMentorReviewReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	review, err := s.engine.GetLastMentorReview(r.Context(), req.SessionToken, req.CourseID, req.TaskID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetLastMentorReview.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetLastMentorReviewResp{
		UserID:         review.UserID,
		TaskID:         req.TaskID,
		CourseID:       req.CourseID,
		MentorID:       review.MentorID,
		Status:         review.Status,
		IsCorrect:      review.IsCorrect,
		CheckedAt:      review.CheckedAt,
		MentorResponse: review.MentorResponse,
	})
}

func (s *Server) GetInternHistoryTasksHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.GetInternHistoryTasksReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	taskIDs, err := s.engine.GetInternHistoryTasks(r.Context(), req.SessionToken, req.CourseID, req.Type)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetInternHistoryTasks.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetHistoryTasksResp{TaskIDs: taskIDs})
}

func (s *Server) GetMentorHistoryTasksHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.GetMentorHistoryTasksReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	taskIDs, err := s.engine.GetMentorHistoryTasks(r.Context(), req.SessionToken, req.CourseID, req.InternID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetMentorHistoryTasks.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetHistoryTasksResp{TaskIDs: taskIDs})
}

func (s *Server) GetTaskHistoryHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req models.GetTaskHistoryReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrBadRequest.Wrap(err))
		return
	}

	result, err := s.engine.GetTaskHistory(r.Context(), req.SessionToken, req.CourseID, req.TaskID, req.InternID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrGetTaskHistory.Wrap(err))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.GetTaskHistoryResp{History: result})
}
