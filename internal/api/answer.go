package api

import (
	"encoding/json"
	"intern-flow/internal/models"
	"net/http"
)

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
