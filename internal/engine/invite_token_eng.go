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

func (e *Engine) isActiveInviteToken(ctx context.Context, code string) error {
	if ok, err := e.store.IsInviteCode(ctx, code); err != nil {
		return models.ErrFindInviteToken.Wrap(err)
	} else if !ok {
		return models.ErrInviteNotExists
	}
	return nil
}

func (e *Engine) fillByNewInviteToken(ctx context.Context, userID int64, invite *models.InviteCode) error {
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

func (e *Engine) CreateInvite(ctx context.Context, token string, invite *models.InviteCode) error {
	userID, err := e.ValidateSession(token)
	if err != nil {
		return models.ErrInactiveSession.Wrap(err)
	}

	if user, err := e.store.GetCourseCreator(ctx, invite.CourseID); err != nil {
		return models.ErrGetCourseCreator.Wrap(err)
	} else if user.UserID == userID {
		if err := e.fillByNewInviteToken(ctx, userID, invite); err != nil {
			return err
		}
	} else {

		if invite.TargetRole != models.RoleTypeIntern {
			return models.ErrAccessDenied
		}

		if err := e.isEnrollAsMentor(ctx, userID, invite.CourseID); err != nil {
			return err
		}

		if err := e.fillByNewInviteToken(ctx, userID, invite); err != nil {
			return err
		}
	}

	return nil
}

func (e *Engine) ActivateInvite(ctx context.Context, token, code string) (*models.InviteCode, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if err := e.isActiveInviteToken(ctx, code); err != nil {
		return nil, err
	}

	inviteCode, err := e.store.UseInviteCode(ctx, userID, code)
	if err != nil {
		return nil, models.ErrUseInviteToken.Wrap(err)
	}

	return inviteCode, nil

}

func (e *Engine) GetCreatedInviteCodes(ctx context.Context, token string) ([]models.InviteCode, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, models.ErrInactiveSession.Wrap(err)
	}

	if err := e.isActiveMentorAdmin(ctx, userID); err != nil {
		return nil, err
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

	if err := e.isActiveAdminAndCourseCreator(ctx, userID, courseID); err != nil {
		return nil, err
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
		if err := e.isActiveAdminAndCourseCreator(ctx, userID, inviteCode.CourseID); err != nil {
			return err
		}
	}

	if err := e.store.DeleteInviteCode(ctx, code); err != nil {
		return models.ErrDBDeleteInviteCode.Wrap(err)
	}

	return nil
}
