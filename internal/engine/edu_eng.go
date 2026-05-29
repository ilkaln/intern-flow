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
		return 0, models.ErrAccessDenied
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
		return 0, models.ErrAccessDenied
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

func (e *Engine) DeleteTrack(ctx context.Context, token string, trackID int64) error {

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

	if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
		return 0, models.ErrCheckAdmin.Wrap(err)
	} else if !ok {
		return 0, models.ErrAccessDenied
	}

	oldCourse, err := e.store.GetCourseByID(ctx, course.CourseID)
	if err != nil {
		return 0, models.ErrGetCourseByID.Wrap(err)
	}

	if oldCourse.CreatorID != userID {
		return 0, models.ErrAccessDenied
	}

	if err := e.store.UpdateCourse(ctx, course); err != nil {
		return 0, models.ErrUpdateCourse.Wrap(err)
	}

	if err := e.store.UpdateCourseTracks(ctx, course.CourseID, trackIDs); err != nil {
		return course.CourseID, models.ErrAddTracksToCourse.Wrap(err)
	}

	return course.CourseID, nil
}

func (e *Engine) DeleteCourse(ctx context.Context, token string, courseID int64) error {
	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
		return models.ErrCheckAdmin.Wrap(err)
	} else if !ok {
		return models.ErrAccessDenied
	}
	if courseCreator, err := e.store.GetCourseCreator(ctx, courseID); err != nil {
		return models.ErrGetCourseCreator.Wrap(err)
	} else if courseCreator.UserID != userID {
		return models.ErrAccessDenied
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
		return models.ErrAccessDenied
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
		if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
			return models.ErrCheckAdmin.Wrap(err)
		} else if !ok {
			return models.ErrAccessDenied
		}
		if courseCreator, err := e.store.GetCourseCreator(ctx, courseID); err != nil {
			return models.ErrGetCourseCreator.Wrap(err)
		} else if courseCreator.UserID != userID {
			return models.ErrAccessDenied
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
		return models.ErrAccessDenied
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
		if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
			return models.ErrCheckAdmin.Wrap(err)
		} else if !ok {
			return models.ErrAccessDenied
		}
		if courseCreator, err := e.store.GetCourseCreator(ctx, courseID); err != nil {
			return models.ErrGetCourseCreator.Wrap(err)
		} else if courseCreator.UserID != userID {
			return models.ErrAccessDenied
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
		if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
			return models.ErrCheckAdmin.Wrap(err)
		} else if !ok {
			return models.ErrAccessDenied
		}
		if courseCreator, err := e.store.GetCourseCreator(ctx, courseID); err != nil {
			return models.ErrGetCourseCreator.Wrap(err)
		} else if courseCreator.UserID != userID {
			return models.ErrAccessDenied
		}
	}

	if err := e.store.RemoveTrackFromCourseByPosition(ctx, courseID, position); err != nil {
		return models.ErrRemoveTrackFromCourse.Wrap(err)
	}
	return nil
}

// func (e *Engine) GetUserCoursesByRole(ctx context.Context, token string, role models.RoleType) ([]models.Course, error) {

// 	userID, err := e.ValidateSession(token)
// 	if err != nil {
// 		return nil, fmt.Errorf("Unauthorized user: %w", err)
// 	}

// 	courses, err := e.store.GetUserCoursesByRole(ctx, userID, role)
// 	if err != nil {
// 		return nil, fmt.Errorf("Failed getting courses list: %w", err)
// 	}

// 	return courses, nil
// }

// func (e *Engine) GetCreatedCourses(ctx context.Context, token string) (*[]models.Course, error) {

// 	userID, err := e.ValidateSession(token)
// 	if err != nil {
// 		return nil, fmt.Errorf("Unauthorized user: %w", err)
// 	}

// 	if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
// 		return nil, fmt.Errorf("Faled role checking: %w", err)
// 	} else if !ok {
// 		return nil, ErrAccessDenied
// 	}

// 	courses, err := e.store.GetCreatedCourses(ctx, userID)
// 	if err != nil {
// 		return nil, fmt.Errorf("Failed getting courses list: %w", err)
// 	}

// 	return &courses, nil
// }

// func (e *Engine) GetInternTracksIntoCourse(ctx context.Context, token string, courseID int64) ([]models.Track, error) {

// 	userID, err := e.ValidateSession(token)
// 	if err != nil {
// 		return nil, fmt.Errorf("Unauthorized user: %w", err)
// 	}

// 	if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
// 		return nil, fmt.Errorf("Faled role checking: %w", err)
// 	} else if !ok {
// 		return nil, ErrAccessDenied
// 	}

// 	tracks, err := e.store.GetCreatedCourses(ctx, userID)
// 	if err != nil {
// 		return  nil, fmt.Errorf("Failed getting courses list: %w", err)
// 	}

// 	return &courses, nil
// }
