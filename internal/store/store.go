package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrEmailExists  = errors.New("email already registered")
)

// User is a registered API user.
type User struct {
	ID        int64  `json:"id"`
	UserName  string `json:"user_name"`
	Email     string `json:"email"`
	APIKey    string `json:"api_key,omitempty"`
	CreatedAt string `json:"created_at"`
}

// Store provides persistence for users and daily request counters.
type Store struct {
	db *sql.DB
}

// Open opens (and initializes) the SQLite database at path.
func Open(path string) (*Store, error) {
	if path == "" {
		path = ":memory:"
	}

	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	// SQLite handles one writer at a time; a single connection avoids
	// SQLITE_BUSY errors and keeps in-memory databases consistent.
	db.SetMaxOpenConns(1)

	pragmas := []string{
		"PRAGMA busy_timeout = 5000",
		"PRAGMA foreign_keys = ON",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			db.Close()
			return nil, fmt.Errorf("set pragma %q: %w", p, err)
		}
	}

	// WAL is not supported for in-memory databases.
	if path != ":memory:" {
		if _, err := db.Exec("PRAGMA journal_mode = WAL"); err != nil {
			db.Close()
			return nil, fmt.Errorf("enable WAL: %w", err)
		}
	}

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("create schema: %w", err)
	}

	return &Store{db: db}, nil
}

const schema = `
CREATE TABLE IF NOT EXISTS users (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	user_name  TEXT NOT NULL,
	email      TEXT NOT NULL UNIQUE,
	api_key    TEXT NOT NULL UNIQUE,
	created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

CREATE TABLE IF NOT EXISTS rate_limits (
	identity TEXT NOT NULL,
	day      TEXT NOT NULL,
	count    INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (identity, day)
);
`

// Close closes the underlying database.
func (s *Store) Close() error {
	return s.db.Close()
}

// CreateUser registers a new user and returns it with a freshly generated API key.
func (s *Store) CreateUser(ctx context.Context, userName, email string) (User, error) {
	userName = strings.TrimSpace(userName)
	email = strings.ToLower(strings.TrimSpace(email))

	var exists int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM users WHERE email = ?`, email).Scan(&exists)
	if err == nil {
		return User{}, ErrEmailExists
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return User{}, fmt.Errorf("check existing user: %w", err)
	}

	key, err := generateAPIKey()
	if err != nil {
		return User{}, err
	}

	res, err := s.db.ExecContext(ctx,
		`INSERT INTO users (user_name, email, api_key) VALUES (?, ?, ?)`,
		userName, email, key,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return User{}, ErrEmailExists
		}
		return User{}, fmt.Errorf("insert user: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return User{}, fmt.Errorf("last insert id: %w", err)
	}

	user := User{ID: id, UserName: userName, Email: email, APIKey: key}
	if err := s.db.QueryRowContext(ctx,
		`SELECT created_at FROM users WHERE id = ?`, id,
	).Scan(&user.CreatedAt); err != nil {
		return User{}, fmt.Errorf("read created_at: %w", err)
	}

	return user, nil
}

// UserByAPIKey returns the user owning the given API key.
func (s *Store) UserByAPIKey(ctx context.Context, apiKey string) (User, error) {
	var u User
	err := s.db.QueryRowContext(ctx,
		`SELECT id, user_name, email, created_at FROM users WHERE api_key = ?`, apiKey,
	).Scan(&u.ID, &u.UserName, &u.Email, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("lookup api key: %w", err)
	}
	return u, nil
}

// Consume attempts to record one request for identity on day, up to limit.
// It returns the number of requests used and whether the request is allowed.
func (s *Store) Consume(ctx context.Context, identity, day string, limit int) (int, bool, error) {
	var used int
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO rate_limits (identity, day, count) VALUES (?, ?, 1)
		ON CONFLICT(identity, day) DO UPDATE SET count = count + 1
		WHERE rate_limits.count < ?
		RETURNING count`,
		identity, day, limit,
	).Scan(&used)

	if errors.Is(err, sql.ErrNoRows) {
		// The limit was already reached; fetch the current count for reporting.
		if qerr := s.db.QueryRowContext(ctx,
			`SELECT count FROM rate_limits WHERE identity = ? AND day = ?`,
			identity, day,
		).Scan(&used); qerr != nil {
			return 0, false, fmt.Errorf("read rate limit: %w", qerr)
		}
		return used, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("consume rate limit: %w", err)
	}
	return used, true, nil
}

func generateAPIKey() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate api key: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// NextUTCMidnight returns the next midnight in UTC and the seconds remaining until it.
func NextUTCMidnight(now time.Time) (time.Time, int) {
	now = now.UTC()
	next := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).Add(24 * time.Hour)
	return next, int(next.Sub(now).Seconds())
}
