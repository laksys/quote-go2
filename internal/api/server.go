package api

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"quote/internal/store"
)

const (
	unregisteredDailyLimit = 2
	registeredDailyLimit   = 5
)

// Server holds dependencies shared by the HTTP handlers.
type Server struct {
	logger  *slog.Logger
	store   *store.Store
	handler http.Handler
}

// NewServer builds the HTTP handler with all routes and middleware applied.
func NewServer(logger *slog.Logger, st *store.Store) http.Handler {
	s := &Server{logger: logger, store: st}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealth)
	mux.HandleFunc("GET /api/v1/quotes", handleListQuotes)
	mux.HandleFunc("GET /api/v1/quotes/random", handleRandomQuote)
	mux.HandleFunc("POST /api/v1/users", s.handleRegister)

	s.handler = LoggingMiddleware(logger, RateLimitMiddleware(logger, st, mux))
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.handler.ServeHTTP(w, r)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func handleRandomQuote(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, RandomQuote())
}

func handleListQuotes(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, quotes)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		slog.Error("failed to encode response", "error", err)
	}
}
