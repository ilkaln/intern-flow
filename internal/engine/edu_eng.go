package engine

import (
	"context"
	"intern-flow/internal/crypto"
	"intern-flow/internal/models"
	"time"
)

// TASK

func (e *Engine) CreateTask(ctx context.Context, token string, task *models.Task) (int64, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return 0, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsRole(ctx, userID, models.RoleTypeMentor); err != nil {
		return 0, models.ErrCheckRole.Wrap(err)
	} else if !ok {
		if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
			return 0, models.ErrCheckAdmin.Wrap(err)
		} else if !ok {
			return 0, models.ErrAccessDenied
		}
	}

	task.TaskID, err = crypto.GenerateUniqueID()
	if err != nil {
		return 0, models.ErrGenerateID.Wrap(err)
	}

	task.CreatorID = userID
	task.CreationTime = time.Now()

	if err := e.store.AddTask(ctx, task); err != nil {
		return 0, models.ErrAddTask.Wrap(err)
	}

	return task.TaskID, nil
}

func (e *Engine) UpdateTask(ctx context.Context, token string, task *models.Task) (int64, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return 0, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsRole(ctx, userID, models.RoleTypeMentor); err != nil {
		return 0, models.ErrCheckRole.Wrap(err)
	} else if !ok {
		return 0, models.ErrAccessDenied
	}

	oldTask, err := e.store.GetTaskByID(ctx, task.TaskID)
	if err != nil {
		return 0, models.ErrGetTaskByID.Wrap(err)
	}

	if oldTask.CreatorID != userID {
		return 0, models.ErrAccessDenied
	}

	if err := e.store.UpdateTask(ctx, task); err != nil {
		return 0, models.ErrUpdateTask.Wrap(err)
	}

	return task.TaskID, nil
}

func (e *Engine) GetTask(ctx context.Context, token string, taskID int64) (*models.Task, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsRole(ctx, userID, models.RoleTypeMentor); err != nil {
		return nil, models.ErrCheckRole
	} else if !ok {
		if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
			return nil, models.ErrCheckAdmin
		} else if !ok {
			return nil, models.ErrAccessDenied
		}
	}

	task, err := e.store.GetTaskByID(ctx, taskID)
	if err != nil {
		return nil, models.ErrGetTaskByID.Wrap(err)
	}

	return task, nil
}

func (e *Engine) GetTaskInfo(ctx context.Context, token string, taskID int64) (*models.TaskInfo, error) {

	_, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	task, err := e.store.GetTaskByID(ctx, taskID)
	if err != nil {
		return nil, models.ErrGetTaskByID.Wrap(err)
	}

	return &models.TaskInfo{
		TaskID:       taskID,
		CreatorID:    task.CreatorID,
		Name:         task.Name,
		Description:  task.Description,
		Type:         task.Type,
		TimeLimit:    task.TimeLimit,
		CreationTime: task.CreationTime,
	}, nil
}

func (e *Engine) DeleteTask(ctx context.Context, token string, taskID int64) error {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsRole(ctx, userID, models.RoleTypeMentor); err != nil {
		return models.ErrCheckRole.Wrap(err)
	} else if !ok {
		return models.ErrAccessDenied
	}

	task, err := e.store.GetTrackByID(ctx, taskID)
	if err != nil {
		return models.ErrGetTrackByID.Wrap(err)
	}
	if task.CreatorID != userID {
		return models.ErrAccessDenied
	}

	if err := e.store.DeleteTask(ctx, taskID); err != nil {
		return models.ErrDBDeleteTask.Wrap(err)
	}
	return nil
}

// TRACK

func (e *Engine) CreateTrack(ctx context.Context, token string, track *models.Track, taskIDs []int64) (int64, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return 0, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsRole(ctx, userID, models.RoleTypeMentor); err != nil {
		return 0, models.ErrCheckRole.Wrap(err)
	} else if !ok {
		if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
			return 0, models.ErrCheckAdmin.Wrap(err)
		} else if !ok {
			return 0, models.ErrAccessDenied
		}
	}

	track.TrackID, err = crypto.GenerateUniqueID()
	if err != nil {
		return 0, models.ErrGenerateID.Wrap(err)
	}

	track.CreatorID = userID
	track.CreationTime = time.Now()

	if err := e.store.AddTrack(ctx, track); err != nil {
		return 0, models.ErrCreateTrack.Wrap(err)
	}

	if err := e.store.AddTasksToTrack(ctx, track.TrackID, taskIDs); err != nil {
		return track.TrackID, models.ErrAddTasksToTrack.WrapWithComment(err, "but track was created")
	}

	return track.TrackID, nil
}

func (e *Engine) UpdateTrack(ctx context.Context, token string, track *models.Track, taskIDs []int64) (int64, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return 0, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsRole(ctx, userID, models.RoleTypeMentor); err != nil {
		return 0, models.ErrCheckRole.Wrap(err)
	} else if !ok {
		return 0, models.ErrAccessDenied
	}

	oldTrack, err := e.store.GetTrackByID(ctx, track.TrackID)
	if err != nil {
		return 0, models.ErrGetTrackByID.Wrap(err)
	}

	if oldTrack.CreatorID != userID {
		return 0, models.ErrAccessDenied
	}

	if err := e.store.UpdateTrack(ctx, track); err != nil {
		return 0, models.ErrUpdateTrack.Wrap(err)
	}

	if err := e.store.UpdateTrackTasks(ctx, track.TrackID, taskIDs); err != nil {
		return track.TrackID, models.ErrAddTasksToTrack.Wrap(err)
	}

	return track.TrackID, nil
}

func (e *Engine) GetTrack(ctx context.Context, token string, trackID int64) (*models.Track, error) {

	_, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	track, err := e.store.GetTrackByID(ctx, trackID)
	if err != nil {
		return nil, models.ErrGetTrackByID.Wrap(err)
	}

	return track, nil
}

func (e *Engine) DeleteTrack(ctx context.Context, token string, trackID int64) error {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsRole(ctx, userID, models.RoleTypeMentor); err != nil {
		return models.ErrCheckRole.Wrap(err)
	} else if !ok {
		if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
			return models.ErrCheckAdmin.Wrap(err)
		} else if !ok {
			return models.ErrAccessDenied
		}
	}

	track, err := e.store.GetTrackByID(ctx, trackID)
	if err != nil {
		return models.ErrGetTrackByID.Wrap(err)
	}
	if track.CreatorID != userID {
		return models.ErrAccessDenied
	}

	if err := e.store.DeleteTrack(ctx, trackID); err != nil {
		return models.ErrDBDeleteTrack.Wrap(err)
	}
	return nil
}

// COURSE

func (e *Engine) CreateCourse(ctx context.Context, token string, course *models.Course, trackIDs []int64) (int64, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return 0, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
		return 0, models.ErrCheckAdmin.Wrap(err)
	} else if !ok {
		return 0, models.ErrAccessDenied
	}

	course.CourseID, err = crypto.GenerateUniqueID()
	if err != nil {
		return 0, models.ErrGenerateID.Wrap(err)
	}

	course.CreatorID = userID
	course.CreationTime = time.Now()

	if err := e.store.AddCourse(ctx, course); err != nil {
		return 0, models.ErrCreateCourse.Wrap(err)
	}

	if err := e.store.AddTracksToCourse(ctx, course.CourseID, trackIDs); err != nil {
		return course.CourseID, models.ErrAddTracksToCourse.Wrap(err)
	}

	return course.CourseID, nil
}

func (e *Engine) UpdateCourse(ctx context.Context, token string, course *models.Course, trackIDs []int64) (int64, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return 0, models.ErrInactiveSession.Wrap(err)
	}

	if err := e.isActiveAdminAndCourseCreator(ctx, userID, course.CourseID); err != nil {
		return 0, err
	}

	if err := e.store.UpdateCourse(ctx, course); err != nil {
		return 0, models.ErrUpdateCourse.Wrap(err)
	}

	if err := e.store.UpdateCourseTracks(ctx, course.CourseID, trackIDs); err != nil {
		return course.CourseID, models.ErrAddTracksToCourse.Wrap(err)
	}

	return course.CourseID, nil
}

func (e *Engine) GetCourse(ctx context.Context, token string, courseID int64) (*models.Course, error) {

	_, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	course, err := e.store.GetCourseByID(ctx, courseID)
	if err != nil {
		return nil, models.ErrGetCourseByID.Wrap(err)
	}

	return course, nil
}

func (e *Engine) DeleteCourse(ctx context.Context, token string, courseID int64) error {
	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if err := e.isActiveAdminAndCourseCreator(ctx, userID, courseID); err != nil {
		return err
	}

	if err := e.store.DeleteCourse(ctx, courseID); err != nil {
		return models.ErrDBDeleteCourse.Wrap(err)
	}
	return nil
}

// ATTACH

func (e *Engine) AddTaskToTrack(ctx context.Context, token string, trackID, taskID int64, position int) error {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsRole(ctx, userID, models.RoleTypeMentor); err != nil {
		return models.ErrCheckRole.Wrap(err)
	} else if !ok {
		if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
			return models.ErrCheckAdmin.Wrap(err)
		} else if !ok {
			return models.ErrAccessDenied
		}
	}

	track, err := e.store.GetTrackByID(ctx, trackID)
	if err != nil {
		return models.ErrGetTrackByID.Wrap(err)
	}

	if track.CreatorID != userID {
		return models.ErrAccessDenied
	}

	if err := e.store.AddTaskToTrackByPosition(ctx, trackID, taskID, position); err != nil {
		return models.ErrAddTaskToTrack.Wrap(err)
	}

	return nil
}

func (e *Engine) AddTrackToCourse(ctx context.Context, token string, courseID, trackID int64, position int) error {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, models.RoleTypeMentor); err != nil {
		return models.ErrCheckRole.Wrap(err)
	} else if !ok {
		if err := e.isActiveAdminAndCourseCreator(ctx, userID, courseID); err != nil {
			return err
		}
	}

	if err := e.store.AddTrackToCourseByPosition(ctx, courseID, trackID, position); err != nil {
		return models.ErrAddTrackToCourse.Wrap(err)
	}

	return nil
}

// REMOVE

func (e *Engine) RemoveTaskFromTrackByID(ctx context.Context, token string, trackID, taskID int64) error {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsRole(ctx, userID, models.RoleTypeMentor); err != nil {
		return models.ErrCheckRole.Wrap(err)
	} else if !ok {
		if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
			return models.ErrCheckAdmin.Wrap(err)
		} else if !ok {
			return models.ErrAccessDenied
		}
	}

	track, err := e.store.GetTrackByID(ctx, trackID)
	if err != nil {
		return models.ErrGetTrackByID.Wrap(err)
	}

	if track.CreatorID != userID {
		return models.ErrAccessDenied
	}

	if err := e.store.RemoveTaskFromTrackByID(ctx, trackID, taskID); err != nil {
		return models.ErrrRemoveTaskFormTrack.Wrap(err)
	}
	return nil
}

func (e *Engine) RemoveTaskFromTrackByPosition(ctx context.Context, token string, trackID int64, position int) error {
	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}
	if ok, err := e.store.IsRole(ctx, userID, models.RoleTypeMentor); err != nil {
		return models.ErrCheckRole.Wrap(err)
	} else if !ok {
		return models.ErrAccessDenied
	}

	track, err := e.store.GetTrackByID(ctx, trackID)
	if err != nil {
		return models.ErrGetTrackByID.Wrap(err)
	}

	if track.CreatorID != userID {
		return models.ErrAccessDenied
	}

	if err := e.store.RemoveTaskFromTrackByPosition(ctx, trackID, position); err != nil {
		return models.ErrrRemoveTaskFormTrack.Wrap(err)
	}
	return nil
}

func (e *Engine) RemoveTrackFromCourseByID(ctx context.Context, token string, courseID, trackID int64) error {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, models.RoleTypeMentor); err != nil {
		return models.ErrCheckRole.Wrap(err)
	} else if !ok {
		if err := e.isActiveAdminAndCourseCreator(ctx, userID, courseID); err != nil {
			return err
		}
	}

	if err := e.store.RemoveTrackFromCourseByID(ctx, courseID, trackID); err != nil {
		return models.ErrRemoveTrackFromCourse.Wrap(err)
	}
	return nil
}

func (e *Engine) RemoveTrackFromCourseByPosition(ctx context.Context, token string, courseID int64, position int) error {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, models.RoleTypeMentor); err != nil {
		return models.ErrCheckRole.Wrap(err)
	} else if !ok {
		if err := e.isActiveAdminAndCourseCreator(ctx, userID, courseID); err != nil {
			return err
		}
	}

	if err := e.store.RemoveTrackFromCourseByPosition(ctx, courseID, position); err != nil {
		return models.ErrRemoveTrackFromCourse.Wrap(err)
	}
	return nil
}

// DEADLINES

func (e *Engine) AddDeadlines(ctx context.Context, token string, courseID int64, taskIDs []int64, deadlines []time.Time) error {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, models.RoleTypeMentor); err != nil {
		return models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as mentor")
	} else if !ok {
		if err := e.isActiveAdminAndCourseCreator(ctx, userID, courseID); err != nil {
			return err
		}
	}

	if len(taskIDs) == 0 {
		return nil
	}

	if ok, err := e.store.AreAllTasksBelongToCourse(ctx, courseID, taskIDs); err != nil {
		return models.ErrDBCheckAllTasksBelongToCourse.Wrap(err)
	} else if !ok {
		return models.ErrTaskNotBelongToCourse
	}

	if len(deadlines) == 1 && len(taskIDs) > 1 {
		singleDeadline := deadlines[0]
		deadlines = make([]time.Time, len(taskIDs))
		for i := range deadlines {
			deadlines[i] = singleDeadline
		}
	}

	if err := e.store.AddDeadlines(ctx, courseID, taskIDs, deadlines); err != nil {
		return models.ErrDBAddDeadlines.Wrap(err)
	}

	return nil
}

func (e *Engine) UpdateDeadlines(ctx context.Context, token string, courseID int64, taskIDs []int64, deadlines []time.Time) error {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, models.RoleTypeMentor); err != nil {
		return models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as mentor")
	} else if !ok {
		if err := e.isActiveAdminAndCourseCreator(ctx, userID, courseID); err != nil {
			return err
		}
	}

	if len(taskIDs) == 0 {
		return nil
	}

	if ok, err := e.store.AreAllTasksBelongToCourse(ctx, courseID, taskIDs); err != nil {
		return models.ErrDBCheckAllTasksBelongToCourse.Wrap(err)
	} else if !ok {
		return models.ErrTaskNotBelongToCourse
	}

	if len(deadlines) == 1 && len(taskIDs) > 1 {
		singleDeadline := deadlines[0]
		deadlines = make([]time.Time, len(taskIDs))
		for i := range deadlines {
			deadlines[i] = singleDeadline
		}
	}

	if err := e.store.UpdateDeadlines(ctx, courseID, taskIDs, deadlines); err != nil {
		return models.ErrDBUpdateDeadlines.Wrap(err)
	}

	return nil
}

func (e *Engine) DeleteDeadlines(ctx context.Context, token string, courseID int64, taskIDs []int64) error {
	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, models.RoleTypeMentor); err != nil {
		return models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as mentor")
	} else if !ok {
		if err := e.isActiveAdminAndCourseCreator(ctx, userID, courseID); err != nil {
			return err
		}
	}
	if len(taskIDs) == 0 {
		return nil
	}

	if ok, err := e.store.AreAllTasksBelongToCourse(ctx, courseID, taskIDs); err != nil {
		return models.ErrDBCheckAllTasksBelongToCourse.Wrap(err)
	} else if !ok {
		return models.ErrTaskNotBelongToCourse
	}

	if err := e.store.RemoveDeadlines(ctx, courseID, taskIDs); err != nil {
		return models.ErrDBRemoveDeadlines.Wrap(err)
	}

	return nil
}

func (e *Engine) HasDeadline(ctx context.Context, token string, courseID, taskID int64) (bool, error) {

	_, err := e.ValidateSession(token)
	if err != nil {
		return false, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.AreAllTasksBelongToCourse(ctx, courseID, []int64{taskID}); err != nil {
		return false, models.ErrDBCheckAllTasksBelongToCourse.Wrap(err)
	} else if !ok {
		return false, models.ErrTaskNotBelongToCourse
	}

	exists, err := e.store.HasDeadline(ctx, courseID, taskID)
	if err != nil {
		return false, models.ErrDBHasDeadlines.Wrap(err)
	}

	return exists, nil
}

func (e *Engine) GetDeadlines(ctx context.Context, token string, courseID int64, taskIDs []int64) ([]models.TaskDeadline, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, models.RoleTypeIntern); err != nil {
		return nil, models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as intern")
	} else if !ok {
		if err := e.isEnrollAsMentorSpectatorAdmin(ctx, userID, courseID); err != nil {
			return nil, err
		}
		return nil, models.ErrUserNotEnrolled
	}

	if len(taskIDs) == 0 {
		return make([]models.TaskDeadline, 0), nil
	}

	if ok, err := e.store.AreAllTasksBelongToCourse(ctx, courseID, taskIDs); err != nil {
		return nil, models.ErrDBCheckAllTasksBelongToCourse.Wrap(err)
	} else if !ok {
		return nil, models.ErrTaskNotBelongToCourse
	}

	deadlines, err := e.store.GetDeadlines(ctx, courseID, taskIDs)
	if err != nil {
		return nil, models.ErrDBGetDeadlines.Wrap(err)
	}

	return deadlines, nil
}

func (e *Engine) GetCourseDeadlines(ctx context.Context, token string, courseID int64) ([]models.TaskDeadline, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, models.RoleTypeIntern); err != nil {
		return nil, models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as intern")
	} else if !ok {
		if err := e.isEnrollAsMentorSpectatorAdmin(ctx, userID, courseID); err != nil {
			return nil, err
		}
		return nil, models.ErrUserNotEnrolled
	}

	deadlines, err := e.store.GetDeadlinesByCourseID(ctx, courseID)
	if err != nil {
		return nil, models.ErrDBGetDeadlinesByCourseID.Wrap(err)
	}

	return deadlines, nil
}
