# quote

A simple REST API written in Go that serves random technology quotes. Every request is logged as structured JSON with method, path, status, duration, client details, and more.

## Requirements

- Go 1.24+
- systemd (only for running as a Linux service)

## Run locally

```bash
go run .
```

The server listens on `:8080` by default. Override it with `QUOTE_ADDR`:

```bash
QUOTE_ADDR=":9090" go run .
```

## API

| Method | Path                      | Description                     |
| ------ | ------------------------- | ------------------------------- |
| GET    | `/healthz`                | Health check                    |
| GET    | `/api/v1/quotes`          | List all quotes                 |
| GET    | `/api/v1/quotes/random`   | Get a random technology quote   |

Example:

```bash
curl http://localhost:8080/api/v1/quotes/random
```

```json
{"id":5,"text":"Simplicity is the soul of efficiency.","author":"Austin Freeman"}
```

## Logging

Each request emits a JSON log line to stdout, for example:

```json
{"time":"2026-12-01T20:23:22Z","level":"INFO","msg":"http request","method":"GET","path":"/api/v1/quotes/random","query":"","remote_addr":"127.0.0.1:54321","user_agent":"curl/8.14.1","referer":"","status":200,"bytes":82,"duration_ms":0}
```

## Install as a systemd service

```bash
./deploy/install.sh
```

The script builds the binary, installs it to `/usr/local/bin/quote`, creates a system `quote` user, installs `deploy/quote.service`, then enables and starts the service.

```bash
systemctl status quote
journalctl -u quote -f
```

To change the listening address, edit `Environment=QUOTE_ADDR=:8080` in `deploy/quote.service` and re-run the installer.

## Make targets

```bash
make build   # build to bin/quote
make run     # run locally
make vet     # run go vet
make fmt     # format code
make install # install as systemd service
```

## Project layout

```
.
├── main.go                  # server setup, config, graceful shutdown
├── internal/api
│   ├── server.go            # routes and handlers
│   ├── quotes.go            # quote data and random selection
│   └── middleware.go        # request logging middleware
└── deploy
    ├── quote.service        # systemd unit
    └── install.sh           # service installer
```

## License

MIT
