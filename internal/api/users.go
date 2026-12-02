package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"strings"

	"quote/internal/store"
)

type registerRequest struct {
	UserName string `json:"user_name"`
	Email    string `json:"email"`
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req registerRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	req.UserName = strings.TrimSpace(req.UserName)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if req.UserName == "" {
		writeError(w, http.StatusBadRequest, "user_name is required")
		return
	}
	if len(req.UserName) > 100 {
		writeError(w, http.StatusBadRequest, "user_name must be at most 100 characters")
		return
	}
	if req.Email == "" {
		writeError(w, http.StatusBadRequest, "email is required")
		return
	}
	addr, err := mail.ParseAddress(req.Email)
	if err != nil || !strings.Contains(addr.Address, "@") {
		writeError(w, http.StatusBadRequest, "email is invalid")
		return
	}

	user, err := s.store.CreateUser(r.Context(), req.UserName, req.Email)
	if errors.Is(err, store.ErrEmailExists) {
		writeError(w, http.StatusConflict, "email already registered")
		return
	}
	if err != nil {
		s.logger.Error("register user failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusCreated, user)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
