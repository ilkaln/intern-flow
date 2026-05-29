package engine

import (
	"context"
	"intern-flow/internal/crypto"
	"intern-flow/internal/models"
	"time"
)

const (
	MinTimeDurationToUpdateLastReqTime = time.Hour
)

func (e *Engine) ValidateSession(token string) (int64, error) {
	e.sessionRWMutex.RLock()
	session, exists := e.sessions[token]
	e.sessionRWMutex.RUnlock()

	if !exists {
		return 0, models.ErrUnauthorized
	}

	now := time.Now()
	if now.Sub(session.timeLastRequest) > sessionTTL {
		return 0, models.ErrUnauthorized
	}

	if now.Sub(session.timeLastRequest) > MinTimeDurationToUpdateLastReqTime {
		e.sessionRWMutex.Lock()
		if s, ok := e.sessions[token]; ok {
			s.timeLastRequest = now
			e.sessions[token] = s
		}
		e.sessionRWMutex.Unlock()
	}

	return session.userID, nil
}

func (e *Engine) CreateInvite(ctx context.Context, token string, invite *models.InviteCode) error {
	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if user, err := e.store.GetCourseCreator(ctx, invite.CourseID); err != nil {
		return models.ErrGetCourseCreator.Wrap(err)
	} else if user.UserID == userID {
		code, err := crypto.GenerateInviteCode(crypto.MinInviteTokenLength)
		if err != nil {
			return models.ErrGenerateInviteToken.Wrap(err)
		}

		invite.Code = code
		invite.CreatorID = userID

		if err := e.store.AddInviteCode(ctx, invite); err != nil {
			return models.ErrAddInviteToken.Wrap(err)
		}

		return nil
	}

	if invite.TargetRole != models.RoleTypeIntern {
		return models.ErrAccessDenied
	}

	if userRoleCourse, err := e.store.GetUserRoleCourse(ctx, userID, invite.CourseID); err != nil {
		return models.ErrGetUserRoleCourse.Wrap(err)
	} else if *userRoleCourse != models.RoleTypeMentor {
		return models.ErrAccessDenied
	}

	code, err := crypto.GenerateInviteCode(crypto.MinInviteTokenLength)
	if err != nil {
		return models.ErrGenerateInviteToken.Wrap(err)
	}

	invite.Code = code
	invite.CreatorID = userID

	if err := e.store.AddInviteCode(ctx, invite); err != nil {
		return models.ErrAddInviteToken.Wrap(err)
	}

	return nil
}

func (e *Engine) ActivateInvite(ctx context.Context, token, code string) (*models.InviteCode, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsInviteCode(ctx, code); err != nil {
		return nil, models.ErrFindInviteToken.Wrap(err)
	} else if !ok {
		return nil, models.ErrInviteNotExists
	}

	inviteCode, err := e.store.UseInviteCode(ctx, userID, code)
	if err != nil {
		return nil, models.ErrUseInviteToken.Wrap(err)
	}

	return inviteCode, nil

}

func (e *Engine) GetUserInviteCodes(ctx context.Context, token string) ([]models.InviteCode, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	inviteCodes, err := e.store.GetInviteCodesByCreatorID(ctx, userID)
	if err != nil {
		return nil, models.ErrGetInviteCodesByCreatorID.Wrap(err)
	}

	return inviteCodes, nil
}

func (e *Engine) GetCourseInviteCodes(ctx context.Context, token string, courseID int64) ([]models.InviteCode, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
		return nil, models.ErrCheckAdmin.Wrap(err)
	} else if !ok {
		return nil, models.ErrAccessDenied
	}
	if courseCreator, err := e.store.GetCourseCreator(ctx, courseID); err != nil {
		return nil, models.ErrGetCourseCreator.Wrap(err)
	} else if courseCreator.UserID != userID {
		return nil, models.ErrAccessDenied
	}

	inviteCodes, err := e.store.GetInviteCodesByCourseID(ctx, courseID)
	if err != nil {
		return nil, models.ErrGetInviteCodesByCourseID.Wrap(err)
	}

	return inviteCodes, nil
}

func (e *Engine) DeleteInviteCode(ctx context.Context, token string, code string) error {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	inviteCode, err := e.store.GetInviteCodesByCode(ctx, code)
	if err != nil {
		return models.ErrGetInviteCodesByCode.Wrap(err)
	}

	if userID != inviteCode.CreatorID {
		if ok, err := e.store.IsAdmin(ctx, userID); err != nil {
			return models.ErrCheckAdmin.Wrap(err)
		} else if !ok {
			return models.ErrAccessDenied
		}
		if courseCreator, err := e.store.GetCourseCreator(ctx, inviteCode.CourseID); err != nil {
			return models.ErrGetCourseCreator.Wrap(err)
		} else if courseCreator.UserID != userID {
			return models.ErrAccessDenied
		}
	}

	if err := e.store.DeleteInviteCode(ctx, code); err != nil {
		return models.ErrDBDeleteInviteCode.Wrap(err)
	}

	return nil
}
