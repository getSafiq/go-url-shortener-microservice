# go-url-shortener-microservice

[![CI](https://github.com/getSafiq/go-url-shortener-microservice/actions/workflows/ci.yml/badge.svg)](https://github.com/getSafiq/go-url-shortener-microservice/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go&logoColor=white)](https://go.dev/)

A production-ready, clean-architecture URL shortener microservice in Go with **PostgreSQL** persistence, **Redis** cache-aside acceleration, **click analytics**, embedded **OpenAPI 3.1** documentation, and **Docker Compose** orchestration.

## Why / Benefits

- **Clean hexagonal boundaries**: Core domain models and ports (`URLRepository`, `Cache`) are completely decoupled from HTTP, PostgreSQL (`pgx/v5`), and Redis (`go-redis/v9`), making testing instant and infrastructure swappable.
- **Sub-millisecond redirects**: Cache-aside lookup serves hot short codes straight from Redis and automatically invalidates entries on deletion.
- **Actionable link analytics**: Every redirect records timestamp, referrer, user-agent, and client IP, exposed through a clean summary API with top-referrer rollups.
- **Interactive API docs included**: Serves both raw `/openapi.yaml` and Swagger UI at `/docs` directly from the binary via `go:embed`.

## Use Cases

1. **Marketing & Campaign Tracking**: Generate branded custom aliases with TTL expiration and monitor top traffic referrers.
2. **Internal Enterprise Link Hub**: Host a private company short-link service backed by PostgreSQL and Redis.
3. **Go Clean Architecture Reference**: Use as a blueprint for layered Go microservices with `net/http` routing, graceful shutdown, and repository abstractions.

## Who It's For

- Backend engineers building Go REST microservices.
- Engineering teams seeking a self-hosted, auditable URL shortener.
- Developers learning hexagonal architecture, cache-aside patterns, and OpenAPI integration in Go.

## Features

- Cryptographically random 7-character Base62 short codes with automatic collision retries
- Custom vanity aliases (`custom_code`) and optional link expiration (`ttl_seconds`)
- Cache-aside Redis layer with automatic fallback to PostgreSQL (and zero-setup in-memory mode for local development)
- Click analytics endpoint (`total_clicks`, `top_referrers`, `recent_clicks`)
- Embedded OpenAPI 3.1 spec (`/openapi.yaml`) and Swagger UI (`/docs`)

## Architecture

```mermaid
flowchart LR
    Client([Client / Browser]) --> HTTP[HTTP Handler + OpenAPI]
    HTTP --> SVC[Shortener Service]
    SVC -->|Cache-Aside| Redis[(Redis Cache)]
    SVC -->|Persistence & Analytics| PG[(PostgreSQL)]
```

## Tech Stack

- **Language**: Go 1.24+ (standard library `net/http` routing & `log/slog`)
- **Database**: PostgreSQL 16 via `github.com/jackc/pgx/v5`
- **Cache**: Redis 7 via `github.com/redis/go-redis/v9`
- **API Spec**: OpenAPI 3.1 + Swagger UI

## Quick Start

### Local (Zero Dependencies — In-Memory Mode)

```bash
git clone https://github.com/getSafiq/go-url-shortener-microservice.git
cd go-url-shortener-microservice
go run ./cmd/server
```

### Docker Compose (Full Stack: App + Postgres + Redis)

```bash
docker compose up --build
```

Open Swagger UI at [http://localhost:8080/docs](http://localhost:8080/docs).

## API Usage Examples

```bash
# Shorten a URL with a custom alias and 24-hour TTL
curl -s -X POST http://localhost:8080/api/v1/urls \
  -H "Content-Type: application/json" \
  -d '{"url":"https://github.com/getSafiq","custom_code":"safiq","ttl_seconds":86400}'

# Follow redirect
curl -i http://localhost:8080/safiq

# Inspect click analytics
curl -s http://localhost:8080/api/v1/urls/safiq/analytics

# Delete short link
curl -i -X DELETE http://localhost:8080/api/v1/urls/safiq
```

## Configuration

| Environment Variable | Default | Description |
| --- | --- | --- |
| `APP_ADDR` | `:8080` | HTTP listen address |
| `BASE_URL` | `http://localhost:8080` | Public base URL used to construct `short_link` |
| `DATABASE_URL` | `""` | PostgreSQL DSN (uses in-memory store if omitted) |
| `REDIS_ADDR` | `""` | Redis `host:port` (uses in-memory cache if omitted) |
| `REDIS_PASSWORD` | `""` | Optional Redis password |

## Testing

```bash
go test -race -v -cover ./...
```

## Project Structure

```text
.
├── cmd/server/main.go         # App wiring & graceful shutdown
├── internal/
│   ├── docs/                  # Embedded OpenAPI 3.1 YAML spec
│   ├── domain/                # Entities, errors, repository & cache ports
│   ├── handler/               # HTTP router, Swagger UI + integration tests
│   ├── repository/            # PostgreSQL, Redis, and in-memory adapters
│   └── service/               # Core shortener use cases + unit tests
├── migrations/001_init.sql    # PostgreSQL schema
├── Dockerfile
├── docker-compose.yml
└── Makefile
```

## Roadmap

- [ ] QR code PNG/SVG generation endpoint (`GET /api/v1/urls/{code}/qr`)
- [ ] Time-series daily click histogram in analytics response
- [ ] Per-IP creation rate limiting middleware
- [ ] Prometheus metrics exporter

## Contributing

Contributions are warmly welcomed! See [CONTRIBUTING.md](CONTRIBUTING.md) and check out [`good first issue`](https://github.com/getSafiq/go-url-shortener-microservice/labels/good%20first%20issue) items to jump in.

## License

This project is licensed under the MIT License — see [LICENSE](LICENSE) for details.

## Author

**MD. Safiqul Islam Sumon**
- GitHub: [@getSafiq](https://github.com/getSafiq)
- LinkedIn: [linkedin.com/in/safiqul-islam-sumon](https://www.linkedin.com/in/safiqul-islam-sumon/)
