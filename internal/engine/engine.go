package engine

import (
	"intern-flow/internal/database"
	"log"
	"sync"
	"time"
)

const (
	sessionTTL        = 24 * time.Hour
	cleanupInterval   = 30 * time.Minute
)

type Session struct {
	userID          int64
	timeLastRequest time.Time
}

type Engine struct {
	store *database.Storage

	sessionRWMutex sync.RWMutex
	sessions       map[string]Session
}

func newEngine(store *database.Storage) *Engine {
	newEngine := Engine{
		store:    store,
		sessions: map[string]Session{},
	}

	go newEngine.startSessionCleaner()

	return &newEngine
}

func (e *Engine) startSessionCleaner() {
	ticker := time.NewTicker(cleanupInterval)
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

	if deletedCount > 0 {log.Printf("[INFO] Cleaned up %d expired sessions", deletedCount) }
}