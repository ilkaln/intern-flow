package engine

import (
	"context"
	"encoding/json"
	"errors"
	"intern-flow/internal/models"
	"log"

	"time"
)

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
		switch task.Type {
		case models.TaskTypeQuiz:
			var ans models.QuizAnswer
			if err := json.Unmarshal(dbAns.GotAnswer, &ans); err != nil {
				return nil, models.ErrFailedUnmarshal.WrapWithComment(err, "quiz answer")
			}
			parsedAnswer = ans

		case models.TaskTypeMultiQuiz:
			var ans models.MultiQuizAnswer
			if err := json.Unmarshal(dbAns.GotAnswer, &ans); err != nil {
				return nil, models.ErrFailedUnmarshal.WrapWithComment(err, "multiquiz answer")
			}
			parsedAnswer = ans

		case models.TaskTypeShortAnswer:
			var ans models.ShortTextAnswer
			if err := json.Unmarshal(dbAns.GotAnswer, &ans); err != nil {
				return nil, models.ErrFailedUnmarshal.WrapWithComment(err, "sort answer")
			}
			parsedAnswer = ans

		case models.TaskTypeLongAnswer:
			var ans models.LongTextAnswer
			if err := json.Unmarshal(dbAns.GotAnswer, &ans); err != nil {
				return nil, models.ErrFailedUnmarshal.WrapWithComment(err, "long answer")
			}
			parsedAnswer = ans

		default:
			return nil, models.ErrUnknownTaskType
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

// ЗАПРОС ПРОСМОТРА ПОСЛЕДНЕГО ОТПРАВЛЕННОГО ОТВЕТА НАСТАВНИКОМ, ЕСЛИ СООТВЕТСТВУЕТ СТАТУС
// ЗАПРОС ПРОСМОТРА ВСЕХ ДОСТУПНЫХ ДЛЯ ПРОВЕРКИ НАСТАВНИКОМ ЗАДАЧЬ
// ЗАПРОС ОЦЕНИВАНИЯ ЗАДАЧИ НАСТАВНИКОМ (ОПИСАНИЕ ДОРАБОТОК ТЕКСТОМ, ПРИКРЕПЛЕННЫЕ ФАЙЛЫ, СТАТУС NEED / COMPLETED И ПРАВИЛЬНОСТЬ)
