package engine

import (
	"context"
	"encoding/json"
	"errors"
	"intern-flow/internal/models"
	"log"

	"time"
)

func (e *Engine) unmarshelTaskAnswer(taskType models.TaskType, gotBytes []byte) (interface{}, error) {
	switch taskType {
	case models.TaskTypeQuiz:
		var ans models.QuizAnswer
		if err := json.Unmarshal(gotBytes, &ans); err != nil {
			return nil, models.ErrFailedUnmarshal.WrapWithComment(err, "quiz answer")
		}
		return ans, nil

	case models.TaskTypeMultiQuiz:
		var ans models.MultiQuizAnswer
		if err := json.Unmarshal(gotBytes, &ans); err != nil {
			return nil, models.ErrFailedUnmarshal.WrapWithComment(err, "multiquiz answer")
		}
		return ans, nil

	case models.TaskTypeShortAnswer:
		var ans models.ShortTextAnswer
		if err := json.Unmarshal(gotBytes, &ans); err != nil {
			return nil, models.ErrFailedUnmarshal.WrapWithComment(err, "sort answer")
		}
		return ans, nil

	case models.TaskTypeLongAnswer:
		var ans models.LongTextAnswer
		if err := json.Unmarshal(gotBytes, &ans); err != nil {
			return nil, models.ErrFailedUnmarshal.WrapWithComment(err, "long answer")
		}
		return ans, nil

	default:
		return nil, models.ErrUnknownTaskType
	}
}

func (e *Engine) compareMultiQuiz(actual []int, expected []int) models.CorrectAnsStatus {
	tempMap := make(map[int]bool)
	for _, val := range expected {
		tempMap[val] = false
	}

	for _, val := range actual {
		if _, ok := tempMap[val]; ok {
			tempMap[val] = true
		} else {
			tempMap[val] = false
		}
	}

	isPartially := false
	isCorrect := true
	for _, val := range tempMap {
		if val {
			isPartially = true
		} else {
			isCorrect = false
		}
	}

	if isCorrect {
		return models.CorrectAns
	} else if isPartially {
		return models.PartiallyWrongAns
	}
	return models.WrongAns
}

func (e *Engine) BeginTaskAnswer(ctx context.Context, token string, courseID, taskID int64) (*models.TaskData, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, models.RoleTypeIntern); err != nil {
		return nil, models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as intern")
	} else if !ok {
		return nil, models.ErrUserNotEnrolled
	}

	if ok, err := e.store.AreAllTasksBelongToCourse(ctx, courseID, []int64{taskID}); err != nil {
		return nil, models.ErrDBCheckAllTasksBelongToCourse.Wrap(err)
	} else if !ok {
		return nil, models.ErrTaskNotBelongToCourse
	}

	task, err := e.store.GetTaskByID(ctx, taskID)
	if err != nil {
		return nil, models.ErrGetTaskByID.Wrap(err)
	}

	state, err := e.store.GetTaskState(ctx, userID, taskID, courseID, string(task.Type), task.TimeLimit)
	if err != nil {
		return nil, models.ErrDBGetAnsState.Wrap(err)
	}

	var beginTime time.Time

	switch state.Status {
	case models.AnsStatusNotStarted:
		if state.Deadline.Valid && time.Now().After(state.Deadline.Time) {
			return nil, models.ErrDeadlinePassed
		}

		startTime, err := e.store.SaveBeginAnswer(ctx, userID, taskID, courseID)
		if err != nil {
			return nil, models.ErrDBSaveBeginAnswer.Wrap(err)
		}
		beginTime = startTime

	case models.AnsStatusInProgress:
		if state.StartedAt.Valid {
			beginTime = state.StartedAt.Time
		} else {
			beginTime = state.UpdatedAt
		}

	case models.AnsStatusNeedsUpdates:
		startTime, err := e.store.SaveBeginAnswer(ctx, userID, taskID, courseID)
		if err != nil {
			return nil, models.ErrDBSaveBeginAnswer.Wrap(err)
		}
		beginTime = startTime

	case models.AnsStatusUnderReview:
		return nil, models.ErrTaskUnderReview

	case models.AnsStatusCompleted:
		return nil, models.ErrTaskAlreadySubmited
	}

	returnTimeLimit := task.TimeLimit
	if task.Type == "long_ans" && state.StartedAt.Valid && state.StartedAt.Time != state.UpdatedAt {
		returnTimeLimit = 0
	}

	taskData := models.TaskData{
		TaskID:      taskID,
		Name:        task.Name,
		Description: task.Description,
		Type:        task.Type,
		BeginAt:     beginTime,
		TimeLimit:   returnTimeLimit,
		Title:       task.Title,
		Content:     task.Content,
		Condition:   task.Condition,
		Variants:    task.AnswerData.Variants,
		Attachments: task.Attachments,
	}

	return &taskData, nil
}

func (e *Engine) SubmitTaskAnswer(ctx context.Context, token string, courseID, taskID int64, taskType models.TaskType,
	userAnswer interface{}, attachingFilesIDs []int64) (models.CorrectAnsStatus, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return "", models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, models.RoleTypeIntern); err != nil {
		return "", models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as intern")
	} else if !ok {
		return "", models.ErrUserNotEnrolled
	}

	if ok, err := e.store.AreAllTasksBelongToCourse(ctx, courseID, []int64{taskID}); err != nil {
		return "", models.ErrDBCheckAllTasksBelongToCourse.Wrap(err)
	} else if !ok {
		return "", models.ErrTaskNotBelongToCourse
	}

	task, err := e.store.GetTaskByID(ctx, taskID)
	if err != nil {
		return "", models.ErrGetTaskByID.Wrap(err)
	}

	state, err := e.store.GetTaskState(ctx, userID, taskID, courseID, string(task.Type), task.TimeLimit)
	if err != nil {
		return "", models.ErrDBGetAnsState.Wrap(err)
	}

	switch state.Status {
	case models.AnsStatusNotStarted:
		log.Printf("[WARNING] DATA CORRUPTION: user ID%d try to submit task: ID%d, type %s, course ID%d", userID, taskID, taskType, courseID)
		return "", models.ErrTaskNotStarted

	case models.AnsStatusCompleted:
		return "", models.ErrTaskAlreadySubmited

	case models.AnsStatusUnderReview:
		return "", models.ErrTaskUnderReview
	}

	if state.Deadline.Valid && time.Now().After(state.Deadline.Time) {
		if !(taskType == models.TaskTypeLongAnswer && state.StartedAt.Valid && state.StartedAt.Time != state.UpdatedAt) {
			return "", models.ErrDeadlinePassed
		}
	}

	switch taskType {

	case models.TaskTypeQuiz:
		ans, ok := userAnswer.(models.QuizAnswer)
		if !ok {
			return "", models.ErrMismatchedAnsType
		}

		if task.AnswerData == nil {
			log.Printf("[CRITICAL] DATA CORRUPTION: nil answer_data into task: ID%d, type %s", taskID, taskType)
			return "", models.ErrAnswerData
		} else if int(ans) < 0 || int(ans) >= len(task.AnswerData.Variants) {
			return "", models.ErrUnrealAnswer
		}

		var resultMessage models.CorrectAnsStatus = models.WrongAns
		if len(task.AnswerData.CorrectIdxs) != 1 {
			log.Printf("[CRITICAL] DATA CORRUPTION: invalid size answer_data.correct_indexes into task: ID%d, type %s", taskID, taskType)
			return "", models.ErrAnswerData
		}
		if int(ans) == task.AnswerData.CorrectIdxs[0] {
			resultMessage = models.CorrectAns
		}

		if err := e.store.SaveAnswer(ctx, userID, taskID, courseID, models.AnsStatusCompleted, resultMessage, ans); err != nil {
			return "", models.ErrDBSaveAnswer.Wrap(err)
		}

		return resultMessage, nil

	case models.TaskTypeMultiQuiz:
		ans, ok := userAnswer.(models.MultiQuizAnswer)
		if !ok {
			return "", models.ErrMismatchedAnsType
		}

		if task.AnswerData == nil {
			log.Printf("[CRITICAL] DATA CORRUPTION: nil answer_data into task: ID%d, type %s", taskID, taskType)
			return "", models.ErrAnswerData
		}
		optionsCount := len(task.AnswerData.Variants)
		for _, idx := range ans {
			if idx < 0 || int(idx) >= optionsCount {
				return "", models.ErrUnrealAnswer
			}
		}
		if len(task.AnswerData.CorrectIdxs) < 2 {
			log.Printf("[CRITICAL] DATA CORRUPTION: invalid size answer_data.correct_indexes into task: ID%d, type %s", taskID, taskType)
			return "", models.ErrAnswerData
		}
		var resultMessage models.CorrectAnsStatus = e.compareMultiQuiz(ans, task.AnswerData.CorrectIdxs)

		if err := e.store.SaveAnswer(ctx, userID, taskID, courseID, models.AnsStatusCompleted, resultMessage, ans); err != nil {
			return "", models.ErrDBSaveAnswer.Wrap(err)
		}

		return resultMessage, nil

	case models.TaskTypeShortAnswer:
		ans, ok := userAnswer.(models.ShortTextAnswer)
		if !ok {
			return "", models.ErrMismatchedAnsType
		}

		if task.AnswerData == nil {
			log.Printf("[CRITICAL] DATA CORRUPTION: nil answer_data into task: ID%d, type %s", taskID, taskType)
			return "", models.ErrAnswerData
		}

		if task.AnswerData.CorrectStr == "" {
			log.Printf("[CRITICAL] DATA CORRUPTION: empty answer_data.correct_string into task: ID%d, type %s", taskID, taskType)
			return "", models.ErrAnswerData
		}

		var resultMessage models.CorrectAnsStatus = models.WrongAns
		if string(ans) == task.AnswerData.CorrectStr {
			resultMessage = models.CorrectAns
		}

		if err := e.store.SaveAnswer(ctx, userID, taskID, courseID, models.AnsStatusCompleted, resultMessage, string(ans)); err != nil {
			return "", models.ErrDBSaveAnswer.Wrap(err)
		}

		return resultMessage, nil

	case models.TaskTypeLongAnswer:
		ans, ok := userAnswer.(models.LongTextAnswer)
		if !ok {
			return "", models.ErrMismatchedAnsType
		}

		if err := e.store.SaveAnswer(ctx, userID, taskID, courseID, models.AnsStatusUnderReview, models.IndefiniteAns, ans); err != nil {
			return "", models.ErrDBSaveAnswer.Wrap(err)
		}

		return models.IndefiniteAns, nil

	default:
		return "", models.ErrUnknownTaskType
	}
}

func (e *Engine) GetLastTaskAnswer(ctx context.Context, token string, courseID, taskID int64) (*models.AnswerInfo, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, models.RoleTypeIntern); err != nil {
		return nil, models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as intern")
	} else if !ok {
		return nil, models.ErrUserNotEnrolled
	}

	if ok, err := e.store.AreAllTasksBelongToCourse(ctx, courseID, []int64{taskID}); err != nil {
		return nil, models.ErrDBCheckAllTasksBelongToCourse.Wrap(err)
	} else if !ok {
		return nil, models.ErrTaskNotBelongToCourse
	}

	task, err := e.store.GetTaskByID(ctx, taskID)
	if err != nil {
		return nil, models.ErrGetTaskByID.Wrap(err)
	}

	dbAns, err := e.store.GetLastAnswer(ctx, userID, taskID, courseID, string(task.Type), task.TimeLimit)
	if err != nil {
		if errors.Is(err, models.ErrObjectNotFound) {
			return &models.AnswerInfo{
				UserID:    userID,
				Type:      task.Type,
				Status:    models.AnsStatusNotStarted,
				IsCorrect: models.IndefiniteAns,
				ParsedAns: nil,
				TrueAns:   nil,
				StartedAt: nil,
				UpdatedAt: time.Now(),
			}, nil
		}
		return nil, models.ErrDBGetLastAnswer.Wrap(err)
	}

	var parsedAnswer interface{}
	var trueAnswer interface{} = nil
	if dbAns.Status == models.AnsStatusCompleted {
		if task.Type == models.TaskTypeShortAnswer {
			trueAnswer = task.AnswerData.CorrectStr
		} else if task.Type != models.TaskTypeLongAnswer {
			trueAnswer = task.AnswerData.CorrectIdxs
		}
	}

	if len(dbAns.GotAnswer) > 0 && string(dbAns.GotAnswer) != "null" {
		if parsedAnswer, err = e.unmarshelTaskAnswer(task.Type, dbAns.GotAnswer); err != nil {
			return nil, err
		}
	}

	return &models.AnswerInfo{
		UserID:    userID,
		Type:      task.Type,
		Status:    dbAns.Status,
		IsCorrect: dbAns.IsCorrect,
		ParsedAns: parsedAnswer,
		TrueAns:   trueAnswer,
		StartedAt: dbAns.StartedAt,
		UpdatedAt: dbAns.UpdatedAt,
	}, nil
}

func (e *Engine) GetTasksForReview(ctx context.Context, token string, courseID int64) ([]models.ReviewTaskItem, error) {

	mentorID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, mentorID, courseID, models.RoleTypeMentor); err != nil {
		return nil, models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as mentor")
	} else if !ok {
		return nil, models.ErrAccessDenied
	}

	tasks, err := e.store.GetMentorTasksForReview(ctx, mentorID, courseID)
	if err != nil {
		return nil, models.ErrDBGetMentorTasksForReview.Wrap(err)
	}

	return tasks, nil
}

func (e *Engine) GetInternAnswerForReview(ctx context.Context, token string, courseID, taskID, internID int64) (*models.AnswerForReview, error) {

	mentorID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, mentorID, courseID, models.RoleTypeMentor); err != nil {
		return nil, models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as mentor")
	} else if !ok {
		return nil, models.ErrAccessDenied
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, internID, courseID, models.RoleTypeIntern); err != nil {
		return nil, models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as intern")
	} else if !ok {
		return nil, models.ErrUserNotEnrolled
	}

	if ok, err := e.store.AreAllInternsAttachedToMentor(ctx, courseID, mentorID, []int64{internID}); err != nil {
		return nil, models.ErrDBCheckAllInternsAttachToMentor.Wrap(err)
	} else if !ok {
		return nil, models.ErrInternNotAttachedToMentor
	}

	if ok, err := e.store.AreAllTasksBelongToCourse(ctx, courseID, []int64{taskID}); err != nil {
		return nil, models.ErrDBCheckAllTasksBelongToCourse.Wrap(err)
	} else if !ok {
		return nil, models.ErrTaskNotBelongToCourse
	}

	task, err := e.store.GetTaskByID(ctx, taskID)
	if err != nil {
		return nil, models.ErrGetTaskByID.Wrap(err)
	}

	dbAns, err := e.store.GetInternAnswerRow(ctx, internID, taskID, courseID)
	if err != nil {
		return nil, models.ErrDBGetLastAnswer.Wrap(err)
	}

	var parsedAnswer interface{}
	if len(dbAns.GotAnswer) > 0 && string(dbAns.GotAnswer) != "null" {
		if parsedAnswer, err = e.unmarshelTaskAnswer(task.Type, dbAns.GotAnswer); err != nil {
			return nil, err
		}
	}

	return &models.AnswerForReview{
		Type:      task.Type,
		Status:    dbAns.Status,
		IsCorrect: dbAns.IsCorrect,
		ParsedAns: parsedAnswer,
		StartedAt: dbAns.StartedAt,
		UpdatedAt: dbAns.UpdatedAt,
	}, nil
}

func (e *Engine) SaveMentorReview(ctx context.Context, token string, reviewedTask models.ReviewedTask) error {

	mentorID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if reviewedTask.Status != models.AnsStatusCompleted && reviewedTask.Status != models.AnsStatusNeedsUpdates {
		return models.ErrInvalidReviewStatus
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, mentorID, reviewedTask.CourseID, models.RoleTypeMentor); err != nil {
		return models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as mentor")
	} else if !ok {
		return models.ErrAccessDenied
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, reviewedTask.InternID, reviewedTask.CourseID, models.RoleTypeIntern); err != nil {
		return models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as intern")
	} else if !ok {
		return models.ErrUserNotEnrolled
	}

	if ok, err := e.store.AreAllInternsAttachedToMentor(ctx, reviewedTask.CourseID, mentorID, []int64{reviewedTask.InternID}); err != nil {
		return models.ErrDBCheckAllInternsAttachToMentor.Wrap(err)
	} else if !ok {
		return models.ErrInternNotAttachedToMentor
	}

	if ok, err := e.store.AreAllTasksBelongToCourse(ctx, reviewedTask.CourseID, []int64{reviewedTask.TaskID}); err != nil {
		return models.ErrDBCheckAllTasksBelongToCourse.Wrap(err)
	} else if !ok {
		return models.ErrTaskNotBelongToCourse
	}

	task, err := e.store.GetTaskByID(ctx, reviewedTask.TaskID)
	if err != nil {
		return models.ErrGetTaskByID.Wrap(err)
	}
	if task.Type != models.TaskTypeLongAnswer {
		return models.ErrIncorrectTaskType.WrapWithComment(nil, "only long_answer tasks can be reviewed by mentor")
	}

	mentorRespBytes, err := json.Marshal(reviewedTask.MentorResponse)
	if err != nil {
		return models.ErrFailedMarshal.Wrap(err)
	}

	if err := e.store.SaveMentorReview(ctx, reviewedTask.InternID, reviewedTask.TaskID, reviewedTask.CourseID,
		mentorID, reviewedTask.Status, reviewedTask.IsCorrect, mentorRespBytes); err != nil {
		return models.ErrDBSaveMentorReview.Wrap(err)
	}

	return nil
}

func (e *Engine) GetLastMentorReview(ctx context.Context, token string, courseID, taskID int64) (*models.MentorReview, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, models.RoleTypeIntern); err != nil {
		return nil, models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as intern")
	} else if !ok {
		return nil, models.ErrUserNotEnrolled
	}

	task, err := e.store.GetTaskByID(ctx, taskID)
	if err != nil {
		return nil, models.ErrGetTaskByID.Wrap(err)
	}
	if task.Type != models.TaskTypeLongAnswer {
		return nil, models.ErrIncorrectTaskType.WrapWithComment(nil, "only long_answer tasks have mentor reviews")
	}

	dbRev, err := e.store.GetLastMentorReview(ctx, userID, taskID, courseID)
	if err != nil {
		return nil, models.ErrDBGetLastMentorReview.Wrap(err)
	}

	var mentorResp models.TaskHistoryPayload
	if len(dbRev.GotResponse) > 0 && string(dbRev.GotResponse) != "null" {
		if err := json.Unmarshal(dbRev.GotResponse, &mentorResp); err != nil {
			return nil, models.ErrFailedUnmarshal.WrapWithComment(err, "mentor history response")
		}
	}

	return &models.MentorReview{
		MentorID:       dbRev.MentorID,
		Status:         dbRev.Status,
		IsCorrect:      dbRev.IsCorrect,
		CheckedAt:      dbRev.CreatedAt,
		MentorResponse: mentorResp,
	}, nil
}

func (e *Engine) GetInternHistoryTasks(ctx context.Context, token string, courseID int64, taskType models.TaskType) ([]int64, error) {
	internID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, internID, courseID, models.RoleTypeIntern); err != nil {
		return nil, models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as intern")
	} else if !ok {
		return nil, models.ErrUserNotEnrolled
	}

	taskIDs, err := e.store.GetInternHistoryTasks(ctx, internID, courseID, string(taskType))
	if err != nil {
		return nil, models.ErrDBGetInternHistoryTasks.Wrap(err)
	}

	if taskIDs == nil {
		taskIDs = make([]int64, 0)
	}

	return taskIDs, nil
}

func (e *Engine) GetMentorHistoryTasks(ctx context.Context, token string, courseID, internID int64) ([]int64, error) {
	mentorID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, mentorID, courseID, models.RoleTypeMentor); err != nil {
		return nil, models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as mentor")
	} else if !ok {
		return nil, models.ErrAccessDenied
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, internID, courseID, models.RoleTypeIntern); err != nil {
		return nil, models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as target intern")
	} else if !ok {
		return nil, models.ErrUserNotEnrolled
	}

	if ok, err := e.store.AreAllInternsAttachedToMentor(ctx, courseID, mentorID, []int64{internID}); err != nil {
		return nil, models.ErrDBCheckAllInternsAttachToMentor.Wrap(err)
	} else if !ok {
		return nil, models.ErrInternNotAttachedToMentor
	}

	taskIDs, err := e.store.GetMentorHistoryTasks(ctx, internID, courseID, mentorID)
	if err != nil {
		return nil, models.ErrDBGetMentorHistoryTasks.Wrap(err)
	}

	if taskIDs == nil {
		taskIDs = make([]int64, 0)
	}

	return taskIDs, nil
}

func (e *Engine) GetTaskHistory(ctx context.Context, token string, courseID, taskID, internID int64) ([]models.HistoryItem, error) {

	requestingUserID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	task, err := e.store.GetTaskByID(ctx, taskID)
	if err != nil {
		return nil, models.ErrGetTaskByID.Wrap(err)
	}

	dbHistory, err := e.store.GetTaskHistory(ctx, internID, taskID, courseID, requestingUserID)
	if err != nil {
		return nil, models.ErrDBGetTaskHistory.Wrap(err)
	}

	if len(dbHistory) == 0 {
		return nil, models.ErrAccessDenied
	}

	resultItems := make([]models.HistoryItem, 0, len(dbHistory))

	for _, row := range dbHistory {
		item := models.HistoryItem{
			HistoryID: row.HistoryID,
			UserID:    row.UserID,
			AuthorID:  row.AuthorID,
			Status:    row.Status,
			IsCorrect: row.IsCorrect,
			CreatedAt: row.CreatedAt,
		}

		if row.AuthorID != nil && *row.AuthorID != row.UserID {
			item.IsMentorEntry = true
		}

		if item.IsMentorEntry {
			var mentorData models.TaskHistoryPayload
			if err := json.Unmarshal(row.GotAnswer, &mentorData); err != nil {
				return nil, models.ErrFailedUnmarshal.WrapWithComment(err, "history mentor payload")
			}
			item.ParsedPayload = mentorData
		} else {
			if len(row.GotAnswer) != 0 {
				if item.ParsedPayload, err = e.unmarshelTaskAnswer(task.Type, row.GotAnswer); err != nil {
					return nil, err
				}
			}
		}

		resultItems = append(resultItems, item)
	}

	return resultItems, nil
}
