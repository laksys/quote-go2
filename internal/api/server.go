package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// NewServer builds the HTTP handler with all routes and middleware applied.
func NewServer(logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handleHealth)
	mux.HandleFunc("GET /api/v1/quotes/random", handleRandomQuote)
	mux.HandleFunc("GET /api/v1/quotes", handleListQuotes)

	return LoggingMiddleware(logger, mux)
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
