---
description: ISSUE-09 Go/Gin backend scaffold with clean architecture and migrations
---

# ISSUE-09: Backend scaffold

**Phase:** 2 App | **Depends on:** 01 | **Labels:** `backend`, `go`

## Goal
A runnable Gin service following the clean-architecture rule, with config, DB connection, migrations, health endpoint and a local dev compose.

## Tasks (in `backend/`)
1. `go mod init github.com/<user>/jobboard/backend`; add gin, pgx (or sqlx), golang-migrate, go-redis, amqp091-go, golang-jwt, bcrypt (x/crypto), uuid, validator, testify, zerolog/slog.
2. Create the folder layout from rule `02-backend-clean-architecture.md`.
3. `internal/config`: env-based struct (`APP_ENV`, `HTTP_PORT`, `DATABASE_URL`, `REDIS_ADDR`, `REDIS_PASSWORD`, `RABBITMQ_URL`, `JWT_SECRET`, `JWT_TTL`, `UPLOAD_DIR`, `MAX_UPLOAD_MB`, `ADMIN_SEED_EMAIL`, `ADMIN_SEED_PASSWORD`). Fail fast when required values are missing.
4. Domain entities and interfaces (no implementations yet except what health needs): `User`, `Job`, `Application`, `Attachment`; repository interfaces; `PasswordHasher`, `TokenService`, `Cache`, `EventPublisher`, `FileStorage` interfaces.
5. Migrations `0001_init.up/down.sql`: `users(id uuid pk, email unique, name, password_hash, role, is_active, created_at)`, `jobs(id, title, company, location, description, employment_type, salary_range, is_published, created_by, created_at, updated_at)`, `job_attachments(id, job_id, file_name, stored_name, content_type, size, created_at)`, `applications(id, user_id, job_id, cover_letter, cv_stored_name, status, created_at, updated_at, unique(user_id, job_id))`. Indexes on `jobs(is_published, created_at)`, `applications(user_id)`, `applications(job_id)`.
6. `cmd/api/main.go`: load config, connect Postgres, run migrations on start (flag-controlled), build router, graceful shutdown, structured logging, request-id and recovery middleware.
7. `GET /api/v1/health` returning component status.
8. Local dev: `backend/docker-compose.dev.yml` (postgres, redis, rabbitmq) + `.env.example`; Makefile targets `run`, `test`, `lint`, `migrate-up`.
9. Seed admin user on startup if `ADMIN_SEED_EMAIL` is set and no admin exists (usecase-level, idempotent).

## Acceptance criteria
- [ ] `go build ./...`, `go vet ./...`, `golangci-lint run` pass.
- [ ] With the dev compose up, `make run` starts and `/api/v1/health` reports all components `ok`.
- [ ] Migrations apply cleanly up and down.
- [ ] No inner-layer package imports gin/pgx (add a simple test or `depguard` rule enforcing this).

## Verification
```
cd backend
docker compose -f docker-compose.dev.yml up -d
go build ./... && go vet ./... && golangci-lint run && go test ./...
make migrate-up && make run &
curl -s localhost:8080/api/v1/health
```

## Definition of done
Update STATUS.md, commit `feat(backend): scaffold clean architecture service`.
