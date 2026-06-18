package engine

import (
	"context"
	"intern-flow/internal/models"
)

// LOCAL ENGINE CHECK METHODS

func (e *Engine) isActiveMentor(ctx context.Context, userID int64) error {
	if ok, err := e.store.IsRole(ctx, userID, models.RoleTypeMentor); err != nil {
		return models.ErrCheckRole.WrapWithComment(err, "as mentor")
	} else if !ok {
		return models.ErrAccessDenied.WrapWithComment(nil, "not active mentor")
	}
	return nil
}

func (e *Engine) isActiveSpectator(ctx context.Context, userID int64) error {
	if ok, err := e.store.IsRole(ctx, userID, models.RoleTypeSpectator); err != nil {
		return models.ErrCheckRole.WrapWithComment(err, "as spectator")
	} else if !ok {
		return models.ErrAccessDenied.WrapWithComment(nil, "not active spectator")
	}
	return nil
}

func (e *Engine) isActiveAdmin(ctx context.Context, userID int64) error {
	if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
		return models.ErrCheckAdmin.Wrap(err)
	} else if !ok {
		return models.ErrAccessDenied.WrapWithComment(nil, "not active admin")
	}
	return nil
}

func (e *Engine) isActiveMentorAdmin(ctx context.Context, userID int64) error {
	if ok, err := e.store.IsRole(ctx, userID, models.RoleTypeMentor); err != nil {
		return models.ErrCheckRole.WrapWithComment(err, "as mentor")
	} else if !ok {
		if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
			return models.ErrCheckAdmin.Wrap(err)
		} else if !ok {
			return models.ErrAccessDenied.WrapWithComment(nil, "not active mentor and admin")
		}
	}
	return nil
}

func (e *Engine) isActiveMentorSpectatorAdmin(ctx context.Context, userID int64) error {
	if ok, err := e.store.IsRole(ctx, userID, models.RoleTypeMentor); err != nil {
		return models.ErrCheckRole.WrapWithComment(err, "as mentor")
	} else if !ok {
		if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
			return models.ErrCheckAdmin.Wrap(err)
		} else if !ok {
			if ok, err := e.store.IsRole(ctx, userID, models.RoleTypeSpectator); err != nil {
				return models.ErrCheckRole.WrapWithComment(err, "as spectator")
			} else if !ok {
				return models.ErrAccessDenied.WrapWithComment(nil, "not active mentor, spectator and admin")
			}
		}
	}
	return nil
}

func (e *Engine) isActiveAdminAndCourseCreator(ctx context.Context, userID, courseID int64) error {
	if err := e.isActiveAdmin(ctx, userID); err != nil {
		return err
	}

	if creatorID, err := e.store.GetCourseCreator(ctx, courseID); err != nil {
		return models.ErrGetCourseCreator.Wrap(err)
	} else if creatorID.UserID != userID {
		return models.ErrAccessDenied.WrapWithComment(nil, "not course creator")
	}

	return nil
}

func (e *Engine) isActiveCourseMentorAdmin(ctx context.Context, userID, courseID int64) error {
	if ok, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, models.RoleTypeMentor); err != nil {
		return models.ErrCheckRole.WrapWithComment(err, "as mentor")
	} else if !ok {
		if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
			return models.ErrCheckAdmin.Wrap(err)
		} else if !ok {
			return models.ErrAccessDenied.WrapWithComment(nil, "not enroll as mentor and not active admin")
		}

		if creatorID, err := e.store.GetCourseCreator(ctx, courseID); err != nil {
			return models.ErrGetCourseCreator.Wrap(err)
		} else if creatorID.UserID != userID {
			return models.ErrAccessDenied.WrapWithComment(nil, "not course creator")
		}
	}
	return nil
}

func (e *Engine) isCourseCreator(ctx context.Context, userID, courseID int64) error {
	if creatorID, err := e.store.GetCourseCreator(ctx, courseID); err != nil {
		return models.ErrGetCourseCreator.Wrap(err)
	} else if creatorID.UserID != userID {
		return models.ErrAccessDenied.WrapWithComment(nil, "not course creator")
	}
	return nil
}

func (e *Engine) isEnrollAsIntern(ctx context.Context, userID, courseID int64) error {
	if isIntern, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, models.RoleTypeIntern); err != nil {
		return models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as intern")
	} else if !isIntern {
		return models.ErrUserNotEnrolledAsIntern
	}
	return nil
}

func (e *Engine) isEnrollAsMentor(ctx context.Context, userID, courseID int64) error {
	if isMentor, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, models.RoleTypeMentor); err != nil {
		return models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as mentor")
	} else if !isMentor {
		return models.ErrAccessDenied.WrapWithComment(nil, "not enroll as mentor")
	}
	return nil
}

func (e *Engine) isEnrollAsMentorAdmin(ctx context.Context, userID, courseID int64) error {
	if isMentor, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, models.RoleTypeMentor); err != nil {
		return models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as mentor")
	} else if !isMentor {
		if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
			return models.ErrCheckAdmin.Wrap(err)
		} else if !ok {
			return models.ErrAccessDenied.WrapWithComment(nil, "not enroll as mentor and not active admin")
		}

		if err := e.isCourseCreator(ctx, userID, courseID); err != nil {
			return err
		}

	}
	return nil
}

func (e *Engine) isEnrollAsMentorSpectatorAdmin(ctx context.Context, userID, courseID int64) error {
	if isMentor, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, models.RoleTypeMentor); err != nil {
		return models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as mentor")
	} else if !isMentor {
		if isSpectator, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, models.RoleTypeSpectator); err != nil {
			return models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as spectator")
		} else if !isSpectator {
			if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
				return models.ErrCheckAdmin.Wrap(err)
			} else if !ok {
				return models.ErrAccessDenied.WrapWithComment(nil, "not enroll as mentor, sectator and not active admin")
			}

			if err := e.isCourseCreator(ctx, userID, courseID); err != nil {
				return err
			}
		}
	}
	return nil
}

func (e *Engine) isEnrollToCourse(ctx context.Context, userID, courseID int64) error {
	if isIntern, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, models.RoleTypeIntern); err != nil {
		return models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as intern")
	} else if !isIntern {
		if isMentor, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, models.RoleTypeMentor); err != nil {
			return models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as mentor")
		} else if !isMentor {
			if isSpectator, err := e.store.IsUserOnCourseByRole(ctx, userID, courseID, models.RoleTypeSpectator); err != nil {
				return models.ErrFindUserOnCourseByRole.WrapWithComment(err, "as spectator")
			} else if !isSpectator {
				if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
					return models.ErrCheckAdmin.Wrap(err)
				} else if !ok {
					return models.ErrAccessDenied.WrapWithComment(nil, "not enroll as intern, mentor, sectator and not active admin")
				}

				if err := e.isCourseCreator(ctx, userID, courseID); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// GET CREATED EDU

func (e *Engine) GetCreatedTasks(ctx context.Context, token string) ([]models.TaskInfo, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if err := e.isActiveMentorAdmin(ctx, userID); err != nil {
		return nil, err
	}

	tasks, err := e.store.GetCreatedTasks(ctx, userID)
	if err != nil {
		return nil, models.ErrDBGetCreatedTasks.Wrap(err)
	}

	return tasks, nil
}

func (e *Engine) GetCreatedTracks(ctx context.Context, token string) ([]models.TrackInfo, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if err := e.isActiveMentorAdmin(ctx, userID); err != nil {
		return nil, err
	}

	tracks, err := e.store.GetCreatedTracks(ctx, userID)
	if err != nil {
		return nil, models.ErrDBGetCreatedTracks.Wrap(err)
	}

	return tracks, nil
}

func (e *Engine) GetCreatedCoursesWithProgress(ctx context.Context, token string) ([]models.CourseProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if err := e.isActiveAdmin(ctx, userID); err != nil {
		return nil, err
	}

	createdCourseProgress, err := e.store.GetCreatedCoursesProgress(ctx, userID)
	if err != nil {
		return nil, models.ErrGetCreatedCoursesProgress.Wrap(err)
	}

	return createdCourseProgress, nil
}

// GET INTERN'S EDU

func (e *Engine) GetInternCoursesWithProgress(ctx context.Context, token string) ([]models.InternCourseProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	internCourseProgress, err := e.store.GetInternCoursesProgress(ctx, userID)
	if err != nil {
		return nil, models.ErrGetInternCoursesProgress.Wrap(err)
	}

	return internCourseProgress, nil
}

func (e *Engine) GetInternCourseTracksWithProgress(ctx context.Context, token string, courseID int64) ([]models.TrackProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if err := e.isEnrollAsIntern(ctx, userID, courseID); err != nil {
		return nil, err
	}

	tracksProgress, err := e.store.GetInternCourseTracksProgress(ctx, courseID, userID)
	if err != nil {
		return nil, models.ErrGetInternCourseTracksProgress.Wrap(err)
	}

	return tracksProgress, nil
}

func (e *Engine) GetInternTrackTasksWithProgress(ctx context.Context, token string, courseID, trackID int64) ([]models.TaskProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if err := e.isEnrollAsIntern(ctx, userID, courseID); err != nil {
		return nil, err
	}

	tasks, err := e.store.GetInternTrackTasksProgress(ctx, courseID, trackID, userID)
	if err != nil {
		return nil, models.ErrGetInternTrackTasksProgress.Wrap(err)
	}

	return tasks, nil
}

// GET MENTOR'S / SPECTATOR'S EDU

func (e *Engine) GetMentoringCoursesWithProgress(ctx context.Context, token string) ([]models.CourseProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if err := e.isActiveMentor(ctx, userID); err != nil {
		return nil, err
	}

	mentoringCourseProgress, err := e.store.GetMentoringCoursesProgress(ctx, userID)
	if err != nil {
		return nil, models.ErrGetMentorCoursesProgress.Wrap(err)
	}

	return mentoringCourseProgress, nil
}

func (e *Engine) GetSpectatingCoursesWithProgress(ctx context.Context, token string) ([]models.CourseProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if err := e.isActiveSpectator(ctx, userID); err != nil {
		return nil, err
	}

	spectatingCourseProgress, err := e.store.GetSpectatingCoursesProgress(ctx, userID)
	if err != nil {
		return nil, models.ErrGetSpectatorCoursesProgress.Wrap(err)
	}

	return spectatingCourseProgress, nil
}

func (e *Engine) GetCourseTracksStatsWithProgress(ctx context.Context, token string, courseID int64) ([]models.TrackStatsProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}
	if err := e.isEnrollAsMentorSpectatorAdmin(ctx, userID, courseID); err != nil {
		return nil, err
	}

	tracksStats, err := e.store.GetCourseTracksStatsProgress(ctx, courseID)
	if err != nil {
		return nil, models.ErrGetCourseTracksStatsProgress.Wrap(err)
	}

	return tracksStats, nil
}

func (e *Engine) GetTrackTasksStatsWithProgress(ctx context.Context, token string, courseID, trackID int64) ([]models.TaskStatsProgress, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if err := e.isEnrollAsMentorSpectatorAdmin(ctx, userID, courseID); err != nil {
		return nil, err
	}

	tasksStats, err := e.store.GetTrackTasksStatsProgress(ctx, courseID, trackID)
	if err != nil {
		return nil, models.ErrGetTrackTasksStatsProgress.Wrap(err)
	}

	return tasksStats, nil
}

// GET COURSE'S UERS BY ROLE

func (e *Engine) GetCourseUsersByRole(ctx context.Context, token string, courseID int64, role models.RoleType) ([]models.User, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if err := e.isEnrollToCourse(ctx, userID, courseID); err != nil {
		return nil, err
	}

	users, err := e.store.GetCourseUsersByRole(ctx, courseID, role)
	if err != nil {
		return nil, models.ErrGetCourseUsersByRole.Wrap(err)
	}

	return users, nil
}

// ATTACH/DETACH INTERNS TO/FROM MENTOR

func (e *Engine) AttachInternsToMentor(ctx context.Context, token string, internIDs []int64, courseID, mentorID int64) error {

	reqUserID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if reqUserID != mentorID {
		if err := e.isActiveAdminAndCourseCreator(ctx, reqUserID, courseID); err != nil {
			return err
		}
	} else if err := e.isEnrollAsMentor(ctx, mentorID, courseID); err != nil {
		return err
	}

	if ok, err := e.store.AreAllUsersOnCourseByRole(ctx, internIDs, courseID, models.RoleTypeIntern); err != nil {
		return models.ErrCheckRole.Wrap(err)
	} else if !ok {
		return models.ErrNotInternOnCourse
	}

	if err := e.store.AttachInternsToMentor(ctx, internIDs, courseID, mentorID); err != nil {
		return models.ErrDBAttachInternsToMentor.Wrap(err)
	}
	return nil
}

func (e *Engine) AttachAllInternssToMentor(ctx context.Context, token string, courseID, mentorID int64) error {

	reqUserID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if reqUserID != mentorID {
		if err := e.isActiveAdminAndCourseCreator(ctx, reqUserID, courseID); err != nil {
			return err
		}
	} else if err := e.isEnrollAsMentor(ctx, mentorID, courseID); err != nil {
		return err
	}

	interns, err := e.store.GetCourseUsersByRole(ctx, courseID, models.RoleTypeIntern)
	if err != nil {
		return models.ErrGetCourseUsersByRole.Wrap(err)
	}

	var internIDs []int64
	for _, intern := range interns {
		internIDs = append(internIDs, intern.UserID)
	}

	if err := e.store.AttachInternsToMentor(ctx, internIDs, courseID, mentorID); err != nil {
		return models.ErrDBAttachInternsToMentor.Wrap(err)
	}
	return nil
}

func (e *Engine) DetachInternsFromMentor(ctx context.Context, token string, internIDs []int64, courseID, mentorID int64) error {
	reqUserID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if reqUserID != mentorID {
		if err := e.isActiveAdminAndCourseCreator(ctx, reqUserID, courseID); err != nil {
			return err
		}
	} else if err := e.isEnrollAsMentor(ctx, mentorID, courseID); err != nil {
		return err
	}

	if ok, err := e.store.AreAllUsersOnCourseByRole(ctx, internIDs, courseID, models.RoleTypeIntern); err != nil {
		return models.ErrCheckRole.Wrap(err)
	} else if !ok {
		return models.ErrNotInternOnCourse
	}

	if err := e.store.DetachInternssFromMentor(ctx, courseID, mentorID, internIDs); err != nil {
		return models.ErrDBDetachInternsFromMentor.Wrap(err)
	}
	return nil
}

func (e *Engine) DetachAllInternsFromMentor(ctx context.Context, token string, courseID, mentorID int64) error {

	reqUserID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if reqUserID != mentorID {
		if err := e.isActiveAdminAndCourseCreator(ctx, reqUserID, courseID); err != nil {
			return err
		}
	} else if err := e.isEnrollAsMentor(ctx, mentorID, courseID); err != nil {
		return err
	}

	if err := e.store.DetachAllInternsFromMentor(ctx, courseID, mentorID); err != nil {
		return models.ErrDBDetachInternsFromMentor.Wrap(err)
	}

	return nil
}

func (e *Engine) GetMentorInterns(ctx context.Context, token string, courseID int64) ([]models.MentorInternItem, error) {

	mentorID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if err := e.isEnrollAsMentor(ctx, mentorID, courseID); err != nil {
		return nil, err
	}

	interns, err := e.store.GetMentorInterns(ctx, courseID, mentorID)
	if err != nil {
		return nil, models.ErrDBGetMentorInterns.Wrap(err)
	}

	if interns == nil {
		interns = make([]models.MentorInternItem, 0)
	}

	return interns, nil
}
