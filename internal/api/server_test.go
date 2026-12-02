package api

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"quote/internal/store"
)

func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	return NewServer(slog.New(slog.NewTextHandler(io.Discard, nil)), st)
}

func perform(h http.Handler, method, path string, body []byte, headers map[string]string) *httptest.ResponseRecorder {
	var r *http.Request
	if body != nil {
		r = httptest.NewRequest(method, path, bytes.NewReader(body))
	} else {
		r = httptest.NewRequest(method, path, nil)
	}
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func TestHealth(t *testing.T) {
	srv := newTestServer(t)
	rec := perform(srv, http.MethodGet, "/healthz", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestRandomQuote(t *testing.T) {
	srv := newTestServer(t)
	rec := perform(srv, http.MethodGet, "/api/v1/quotes/random", nil, nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("unexpected content type: %s", ct)
	}

	var q Quote
	if err := json.NewDecoder(rec.Body).Decode(&q); err != nil {
		t.Fatalf("decoding response: %v", err)
	}
	if q.ID == 0 || q.Text == "" || q.Author == "" {
		t.Fatalf("incomplete quote: %+v", q)
	}
}

func TestListQuotes(t *testing.T) {
	srv := newTestServer(t)
	rec := perform(srv, http.MethodGet, "/api/v1/quotes", nil, nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var got []Quote
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decoding response: %v", err)
	}
	if len(got) < 20 {
		t.Fatalf("expected at least 20 quotes, got %d", len(got))
	}
}

func TestRandomQuoteOnlyAllowsGet(t *testing.T) {
	srv := newTestServer(t)
	rec := perform(srv, http.MethodPost, "/api/v1/quotes/random", nil, nil)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
	}
}

func TestRegisterUser(t *testing.T) {
	srv := newTestServer(t)
	body := []byte(`{"user_name":"Ada","email":"Ada@Example.com"}`)
	rec := perform(srv, http.MethodPost, "/api/v1/users", body, nil)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, rec.Code, rec.Body.String())
	}

	var u store.User
	if err := json.NewDecoder(rec.Body).Decode(&u); err != nil {
		t.Fatalf("decoding response: %v", err)
	}
	if u.ID == 0 || u.UserName != "Ada" || u.Email != "ada@example.com" || u.APIKey == "" {
		t.Fatalf("unexpected user: %+v", u)
	}

	dup := perform(srv, http.MethodPost, "/api/v1/users", body, nil)
	if dup.Code != http.StatusConflict {
		t.Fatalf("expected status %d for duplicate, got %d", http.StatusConflict, dup.Code)
	}
}

func TestRegisterUserValidation(t *testing.T) {
	srv := newTestServer(t)

	cases := [][]byte{
		[]byte(`{"user_name":"","email":"a@b.com"}`),
		[]byte(`{"user_name":"Bob","email":""}`),
		[]byte(`{"user_name":"Bob","email":"not-an-email"}`),
		[]byte(`not json`),
	}
	for _, body := range cases {
		rec := perform(srv, http.MethodPost, "/api/v1/users", body, nil)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("body %s: expected status %d, got %d", body, http.StatusBadRequest, rec.Code)
		}
	}
}

func TestUnregisteredDailyLimit(t *testing.T) {
	srv := newTestServer(t)

	for i := 1; i <= unregisteredDailyLimit; i++ {
		rec := perform(srv, http.MethodGet, "/api/v1/quotes/random", nil, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d: expected status %d, got %d", i, http.StatusOK, rec.Code)
		}
	}

	rec := perform(srv, http.MethodGet, "/api/v1/quotes/random", nil, nil)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected status %d, got %d", http.StatusTooManyRequests, rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("expected Retry-After header")
	}
}

func TestRegisteredDailyLimit(t *testing.T) {
	srv := newTestServer(t)

	rec := perform(srv, http.MethodPost, "/api/v1/users",
		[]byte(`{"user_name":"Grace","email":"grace@example.com"}`), nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("register: expected %d, got %d", http.StatusCreated, rec.Code)
	}
	var u store.User
	if err := json.NewDecoder(rec.Body).Decode(&u); err != nil {
		t.Fatalf("decoding user: %v", err)
	}

	headers := map[string]string{"X-API-Key": u.APIKey}
	for i := 1; i <= registeredDailyLimit; i++ {
		rec := perform(srv, http.MethodGet, "/api/v1/quotes/random", nil, headers)
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d: expected status %d, got %d: %s", i, http.StatusOK, rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("X-RateLimit-Limit"); got != "5" {
			t.Fatalf("expected limit header 5, got %s", got)
		}
	}

	rec = perform(srv, http.MethodGet, "/api/v1/quotes/random", nil, headers)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected status %d, got %d", http.StatusTooManyRequests, rec.Code)
	}
}

func TestInvalidAPIKey(t *testing.T) {
	srv := newTestServer(t)
	rec := perform(srv, http.MethodGet, "/api/v1/quotes/random", nil,
		map[string]string{"X-API-Key": "does-not-exist"})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestHealthNotRateLimited(t *testing.T) {
	srv := newTestServer(t)
	for i := 0; i < unregisteredDailyLimit+3; i++ {
		rec := perform(srv, http.MethodGet, "/healthz", nil, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("health request %d: expected status %d, got %d", i, http.StatusOK, rec.Code)
		}
	}
}
