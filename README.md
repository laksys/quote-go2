# quote

A simple REST API written in Go that serves random technology quotes. It has user registration backed by SQLite, per-day rate limits, and structured JSON request logging.

## Features

- Random technology quotes
- User registration persisted in SQLite
- API-key based authentication for registered users
- Daily rate limits:
  - Unregistered clients: **2 requests/day** per IP
  - Registered users: **5 requests/day** per API key
- Structured JSON request logging

## Requirements

- Go 1.24+
- A C compiler (`gcc`) for the SQLite driver
- systemd (only for running as a Linux service)

## Run locally

```bash
go run .
```

The server listens on `:8080` by default and stores data in `quote.db`. Override with environment variables:

```bash
QUOTE_ADDR=":9090" QUOTE_DB="data/quote.db" go run .
```

| Variable     | Default      | Description                         |
| ------------ | ------------ | ----------------------------------- |
| `QUOTE_ADDR` | `:8080`      | HTTP listen address                 |
| `QUOTE_DB`   | `quote.db`   | Path to the SQLite database file    |

## API

| Method | Path                    | Description                       |
| ------ | ----------------------- | --------------------------------- |
| GET    | `/healthz`              | Health check (not rate limited)   |
| POST   | `/api/v1/users`         | Register a user                   |
| GET    | `/api/v1/quotes`        | List all quotes                   |
| GET    | `/api/v1/quotes/random` | Get a random technology quote     |

Quote endpoints require no authentication, but the daily limit depends on whether a valid `X-API-Key` header is supplied.

### Register a user

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H 'Content-Type: application/json' \
  -d '{"user_name":"Ada Lovelace","email":"ada@example.com"}'
```

```json
{
  "id": 1,
  "user_name": "Ada Lovelace",
  "email": "ada@example.com",
  "api_key": "6f1c...e9",
  "created_at": "2026-12-02T10:30:00.000Z"
}
```

The `api_key` is returned only once. Use it as the `X-API-Key` header on quote requests.

### Get a random quote

```bash
# Unregistered: 2 requests/day per IP
curl http://localhost:8080/api/v1/quotes/random

# Registered: 5 requests/day
curl http://localhost:8080/api/v1/quotes/random \
  -H "X-API-Key: <your-api-key>"
```

```json
{"id":5,"text":"Simplicity is the soul of efficiency.","author":"Austin Freeman"}
```

### Rate limit responses

Every quote response includes:

```
X-RateLimit-Limit: 5
X-RateLimit-Remaining: 4
X-RateLimit-Reset: 1764720000
```

When the limit is exceeded the API returns `429 Too Many Requests` with a `Retry-After` header:

```json
{"error":"daily request limit reached","limit":5,"used":5,"retry_after":35821}
```

An invalid `X-API-Key` returns `401 Unauthorized`.

## Logging

Each request emits a JSON log line to stdout, for example:

```json
{"time":"2026-12-01T20:23:22Z","level":"INFO","msg":"http request","method":"GET","path":"/api/v1/quotes/random","query":"","remote_addr":"127.0.0.1:54321","user_agent":"curl/8.14.1","referer":"","status":200,"bytes":82,"duration_ms":0}
```

## Install as a systemd service

```bash
./deploy/install.sh
```

The script builds the binary, installs it to `/usr/local/bin/quote`, creates a system `quote` user, installs `deploy/quote.service`, then enables and starts the service. The database is stored at `/var/lib/quote/quote.db` (created and owned automatically by systemd).

```bash
systemctl status quote
journalctl -u quote -f
```

To change the listening address or database path, edit the `Environment=` lines in `deploy/quote.service` and re-run the installer.

## Make targets

```bash
make build   # build to bin/quote
make run     # run locally
make test    # run tests
make vet     # run go vet
make fmt     # format code
make install # install as systemd service
```

## Project layout

```
.
├── main.go                  # server setup, config, graceful shutdown
├── internal
│   ├── api
│   │   ├── server.go        # routes, handlers, limits
│   │   ├── users.go         # user registration handler
│   │   ├── quotes.go        # quote data and random selection
│   │   └── middleware.go    # logging and rate limiting middleware
│   └── store
│       └── store.go         # SQLite users and rate limit counters
└── deploy
    ├── quote.service        # systemd unit
    └── install.sh           # service installer
```

## License

MIT
