package engine

import (
	"context"
	"intern-flow/internal/database"
	"log"
	"sync"
	"time"
)

const (
	sessionTTL                      = 24 * time.Hour
	cleanupSessionTokenInterval     = 30 * time.Minute
	cleanupInviteCodeInterval       = 4 * time.Hour
	cleanupInviteCodeContextTimeout = 10 * time.Second
)

const storagePath string = "./uploads"

type Session struct {
	userID          int64
	timeLastRequest time.Time
}

type Engine struct {
	store *database.Storage

	sessionRWMutex sync.RWMutex
	sessions       map[string]Session

	fileStoragePath string
}

func NewEngine(store *database.Storage) *Engine {
	newEngine := Engine{
		store:           store,
		sessions:        map[string]Session{},
		fileStoragePath: storagePath,
	}

	go newEngine.startSessionCleaner()
	go newEngine.startInviteTokenCleaner()

	return &newEngine
}

func (e *Engine) startInviteTokenCleaner() {
	ticker := time.NewTicker(cleanupInviteCodeInterval)
	defer ticker.Stop()

	for range ticker.C {
		e.cleanExpiredInvites()
	}
}

func (e *Engine) cleanExpiredInvites() {
	ctx, cancel := context.WithTimeout(context.Background(), cleanupInviteCodeContextTimeout)

	defer cancel()

	if err := e.store.ClearUnactiveInviteCodes(ctx); err != nil {
		log.Printf("[ERROR] Failed automatically clear expirштп invite codes: %v", err)
	}
}

func (e *Engine) startSessionCleaner() {
	ticker := time.NewTicker(cleanupSessionTokenInterval)
	defer ticker.Stop()

	for range ticker.C {
		e.cleanExpiredSessions()
	}
}

func (e *Engine) cleanExpiredSessions() {
	e.sessionRWMutex.Lock()

	now := time.Now()

	deletedCount := 0

	for token, session := range e.sessions {
		if now.Sub(session.timeLastRequest) > sessionTTL {
			delete(e.sessions, token)
			deletedCount++
		}
	}

	e.sessionRWMutex.Unlock()

	if deletedCount > 0 {
		log.Printf("[INFO] Cleaned up %d expired sessions", deletedCount)
	}
}
