package engine

import (
	"context"
	"errors"
	"fmt"
	"intern-flow/internal/crypto"
	"intern-flow/internal/models"
	"time"
)

const (
	MinTimeDurationToUpdateLastReqTime = time.Hour
)

var (
	ErrUnauthorized error = errors.New("invalid or expired session token")
	ErrAccessDenied error = errors.New("access denied")
)

func (e *Engine) ValidateSession(token string) (int64, error) {
	e.sessionRWMutex.RLock()
	session, exists := e.sessions[token]
	e.sessionRWMutex.RUnlock()

	if !exists {
		return 0, ErrUnauthorized
	}

	now := time.Now()
	if now.Sub(session.timeLastRequest) > sessionTTL {
		return 0, ErrUnauthorized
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
		return fmt.Errorf("Unauthorized user: %w", err)
	}

	if user, err := e.store.GetCourseCreator(ctx, invite.CourseID); err != nil {
		return fmt.Errorf("Falid geting course creator: %w", err)
	} else if user.UserID == userID {
		code, err := crypto.GenerateInviteCode(crypto.MinInviteTokenLength)
		if err != nil {
			return fmt.Errorf("Falid code generation: %w", err)
		}

		invite.Code = code
		invite.CreatorID = userID

		if err := e.store.AddInviteCode(ctx, invite); err != nil {
			return fmt.Errorf("Falid code registration: %w", err)
		}

		return nil
	}

	if invite.TargetRole != models.RoleTypeIntern {
		return ErrAccessDenied
	}

	if userRoleCourse, err := e.store.GetUserRoleCourse(ctx, userID, invite.CourseID); err != nil {
		return fmt.Errorf("Falid geting user role: %w", err)
	} else if *userRoleCourse != models.RoleTypeMentor {
		return ErrAccessDenied
	}

	code, err := crypto.GenerateInviteCode(crypto.MinInviteTokenLength)
	if err != nil {
		return fmt.Errorf("Falid code generation: %w", err)
	}

	invite.Code = code
	invite.CreatorID = userID

	if err := e.store.AddInviteCode(ctx, invite); err != nil {
		return fmt.Errorf("Falid code registration: %w", err)
	}

	return nil
}

func (e *Engine) ActivateInvite(ctx context.Context, token, code string) (*models.InviteCode, error) {

	userID, err := e.ValidateSession(token)
	if err != nil {
		return nil, fmt.Errorf("Unauthorized user: %w", err)
	}
	
	inviteCode, err := e.store.UseInviteCode(ctx, userID, code)
	if err != nil {
		return nil, fmt.Errorf("Failed processing of invite activation: %w", err)
	}

	return inviteCode, nil

}
