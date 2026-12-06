# Backend Rules (Go/Gin, Clean Architecture)

## Layout
```
backend/
├── cmd/api/main.go                # composition root only
├── internal/
│   ├── domain/                    # entities + repository/service interfaces (no imports of gin, gorm, sql)
│   ├── usecase/                   # application logic; depends only on domain interfaces
│   ├── delivery/http/             # gin handlers, DTOs, middleware, router
│   ├── repository/postgres/       # sqlx/pgx implementations
│   ├── infrastructure/            # redis cache, rabbitmq publisher, file storage, jwt, password hashing
│   └── config/                    # env-based config
├── migrations/                    # golang-migrate SQL files
├── Dockerfile                     # multi-stage, non-root, distroless/alpine
└── Makefile / go.mod
```
Dependency rule: `delivery -> usecase -> domain <- repository/infrastructure`. Inner layers never import outer layers.

## Standards
- Config strictly from environment variables (12-factor). Fail fast on missing config.
- `context.Context` passed through every layer. Wrapped errors (`%w`) and domain error types mapped to HTTP codes in one place.
- Passwords: bcrypt. Auth: JWT access token (short-lived) in `Authorization: Bearer`; role claim checked by middleware (`RequireRole("admin")`).
- Validate input with `binding` tags / validator. Never trust file names: generate UUID names, check size and content-type (pdf/doc/docx/png/jpg), store under a configured directory.
- REST under `/api/v1`. Health: `GET /api/v1/health` (checks DB, Redis, RabbitMQ).
- Redis: cache `GET /jobs` list and job detail with TTL; invalidate on admin write.
- RabbitMQ: publish events to an exchange `jobboard.events`; a small consumer logs them (proof of async flow). Publishing failures must not fail the request (log + continue).
- Tests: table-driven unit tests for usecases using mocks of domain interfaces; at least one integration test for repositories using testcontainers or compose. Target >= 60% coverage on `usecase/`.
- Tooling: `gofmt`, `go vet`, `golangci-lint`. All must pass.
- Provide OpenAPI spec at `backend/api/openapi.yaml` kept in sync with handlers.
