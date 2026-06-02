package api

import (
	"encoding/json"
	"intern-flow/internal/models"
	"log"
	"net/http"
	"runtime/debug"
	"time"
)

func (s *Server) recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("[PANIC RECOVERY] caught a panic: %v\n%s", err, debug.Stack())

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				if err := json.NewEncoder(w).Encode(models.ErrInternalServer); err != nil {
					log.Printf("[PANIC RECOVERY] failed to encode error JSON: %v", err)

					w.Header().Set("Content-Type", "text/plain; charset=utf-8")
					w.Write([]byte("Internal Server Error: critical panic caught and encoder failed"))
				}
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		} else {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}

		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("[REQ] Started: %s %s", r.Method, r.URL.Path)

		next.ServeHTTP(w, r)
		log.Printf("[RES] Finished: %s %s in %v", r.Method, r.URL.Path, time.Since(start))
	})
}
