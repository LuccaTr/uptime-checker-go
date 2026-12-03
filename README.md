# uptime-checker-go

A Go CLI that concurrently checks whether a list of HTTP endpoints is up.
Handy in a cron job, in a CI pipeline, or as a smoke test after a deploy.

## Features

- Concurrent checks with a worker limit (goroutines + semaphore)
- Per-endpoint timeout and expected HTTP status
- Table output with status, HTTP code and latency
- **Exit code 1** if any endpoint is down (easy to wire into alerts and CI)
- Continuous mode with `-interval`
- Tests with `httptest` and CI on GitHub Actions

## Usage

```bash
cp config.example.json config.json
go run . -config config.json
```

Run in a loop every 30 seconds:

```bash
go run . -config config.json -interval 30s
```

Example output:

```
[2026-12-03T10:00:00Z]
NAME         STATUS  CODE  LATENCY  ERROR
google       UP      200   142ms    -
github-api   UP      200   98ms     -
httpbin-204  UP      204   310ms    -
3/3 up
```

## Configuration

```json
[
  { "name": "api", "url": "https://my-api.example.com/health", "expected_status": 200, "timeout_ms": 3000 }
]
```

| Field             | Default | Description                     |
|-------------------|---------|---------------------------------|
| `name`            | —       | Name shown in the report        |
| `url`             | —       | URL to check (GET)              |
| `expected_status` | `200`   | HTTP status considered "UP"     |
| `timeout_ms`      | `5000`  | Maximum time to wait for a reply |

## Tests

```bash
go test -race ./...
```

## Layout

```
.
├── main.go              # CLI: flags, config loading and output
└── checker/
    ├── checker.go       # concurrent check logic
    └── checker_test.go
```
