package api

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"quote/internal/store"
)

// statusRecorder wraps http.ResponseWriter to capture the status code and bytes written.
type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	n, err := r.ResponseWriter.Write(b)
	r.bytes += n
	return n, err
}

// LoggingMiddleware logs details of every incoming request.
func LoggingMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w}

		next.ServeHTTP(rec, r)

		if rec.status == 0 {
			rec.status = http.StatusOK
		}

		logger.Info("http request",
			"method", r.Method,
			"path", r.URL.Path,
			"query", r.URL.RawQuery,
			"remote_addr", r.RemoteAddr,
			"user_agent", r.UserAgent(),
			"referer", r.Referer(),
			"status", rec.status,
			"bytes", rec.bytes,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

// RateLimitMiddleware enforces per-day request limits on quote endpoints.
// Registered users (identified by a valid X-API-Key header) get
// registeredDailyLimit requests per day; everyone else gets
// unregisteredDailyLimit requests per day per client IP.
func RateLimitMiddleware(logger *slog.Logger, st *store.Store, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isQuoteEndpoint(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}

		identity := ""
		limit := unregisteredDailyLimit

		if apiKey := strings.TrimSpace(r.Header.Get("X-API-Key")); apiKey != "" {
			user, err := st.UserByAPIKey(r.Context(), apiKey)
			switch {
			case errors.Is(err, store.ErrUserNotFound):
				writeError(w, http.StatusUnauthorized, "invalid api key")
				return
			case err != nil:
				logger.Error("api key lookup failed", "error", err)
				writeError(w, http.StatusInternalServerError, "internal server error")
				return
			default:
				identity = fmt.Sprintf("user:%d", user.ID)
				limit = registeredDailyLimit
			}
		} else {
			identity = "ip:" + clientIP(r)
		}

		now := time.Now().UTC()
		day := now.Format("2006-01-02")
		used, allowed, err := st.Consume(r.Context(), identity, day, limit)
		if err != nil {
			logger.Error("rate limit check failed", "error", err)
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}

		_, retryAfter := store.NextUTCMidnight(now)
		remaining := limit - used
		if remaining < 0 {
			remaining = 0
		}

		w.Header().Set("X-RateLimit-Limit", strconv.Itoa(limit))
		w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
		w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(now.Unix()+int64(retryAfter), 10))

		if !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusTooManyRequests)
			fmt.Fprintf(w, `{"error":"daily request limit reached","limit":%d,"used":%d,"retry_after":%d}`+"\n", limit, used, retryAfter)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func isQuoteEndpoint(path string) bool {
	return path == "/api/v1/quotes" || strings.HasPrefix(path, "/api/v1/quotes/")
}

// clientIP resolves the client address, honoring common proxy headers.
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if first, _, ok := strings.Cut(xff, ","); ok {
			return strings.TrimSpace(first)
		}
		return strings.TrimSpace(xff)
	}
	if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); ip != "" {
		return ip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
