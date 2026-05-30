package engine

import (
	"context"
	"intern-flow/internal/models"
	"log"
)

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

	task, err := e.store.GetTaskByID(ctx, taskID)
	if err != nil {
		return "", models.ErrGetTaskByID.Wrap(err)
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
			return "", models.ErrSaveAnswer.Wrap(err)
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
			return "", models.ErrSaveAnswer.Wrap(err)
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
			return "", models.ErrProcessingAnswer.Wrap(err)
		}

		return resultMessage, nil

	case models.TaskTypeLongAnswer:
		ans, ok := userAnswer.(models.LongTextAnswer)
		if !ok {
			return "", models.ErrMismatchedAnsType
		}

		if currentStatus, err := e.store.GetTaskStatus(ctx, userID, taskID, courseID); err != nil {
			return "", models.ErrGetAnsStatus.Wrap(err)
		} else if currentStatus == models.AnsStatusCompleted {
			return "", models.ErrDuplicateAnsSubmit
		}

		if err := e.store.SaveAnswer(ctx, userID, taskID, courseID, models.AnsStatusUnderReview, models.Indefinite, ans); err != nil {
			return "", models.ErrProcessingAnswer.Wrap(err)
		}

		return models.Indefinite, nil

	default:
		return "", models.ErrUnknownTaskType
	}
}

// ПОДУМАТЬ НАД ПОЛЕЗНОСТЬЮ СТАТУСА INPROCESS
// ЗАПРОС ПРОСМОТРА ПОСЛЕДНЕГО ОТПРАВЛЕННОГО ОТВЕТА ЗАДАЧИ ОТПРАВИТЕЛЕМ
// ЗАПРОС ПРОСМОТРА ПОСЛЕДНЕГО ОТПРАВЛЕННОГО ОТВЕТА НАСТАВНИКОМ, ЕСЛИ СООТВЕТСТВУЕТ СТАТУС
// ЗАПРОС ПРОСМОТРА ВСЕХ ДОСТУПНЫХ ДЛЯ ПРОВЕРКИ НАСТАВНИКОМ ЗАДАЧЬ
// ЗАПРОС ОЦЕНИВАНИЯ ЗАДАЧИ НАСТАВНИКОМ (ОПИСАНИЕ ДОРАБОТОК ТЕКСТОМ, ПРИКРЕПЛЕННЫЕ ФАЙЛЫ, СТАТУС NEED / COMPLETED И ПРАВИЛЬНОСТЬ)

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
