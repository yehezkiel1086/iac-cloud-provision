---
description: ISSUE-12 Backend admin: job CRUD with file uploads, users with applications, actions, RabbitMQ
---

# ISSUE-12: Admin features

**Phase:** 2 App | **Depends on:** 11 | **Labels:** `backend`, `admin`

## Endpoints (all require role `admin`)
Jobs
- `POST   /api/v1/admin/jobs` create (title, company, location, description, employment_type, salary_range, is_published)
- `PUT    /api/v1/admin/jobs/:id`, `DELETE /api/v1/admin/jobs/:id`
- `PATCH  /api/v1/admin/jobs/:id/publish` {is_published}
- `POST   /api/v1/admin/jobs/:id/attachments` multipart file upload (pdf/png/jpg/docx); `DELETE /api/v1/admin/jobs/:id/attachments/:attId`
- `GET    /api/v1/files/jobs/:attId` download (public for published jobs, otherwise admin only)

Users and applications
- `GET    /api/v1/admin/users?query=&role=&page=` -> users with their applications (job title + status) in a single response (avoid N+1; use a join or two queries)
- `GET    /api/v1/admin/users/:id` -> detail including applications
- `PATCH  /api/v1/admin/users/:id/status` {is_active} (cannot deactivate yourself)
- `DELETE /api/v1/admin/users/:id` (cannot delete yourself; cascade applications)
- `PATCH  /api/v1/admin/applications/:id/status` {status: pending|reviewed|accepted|rejected}
- `GET    /api/v1/admin/applications/:id/cv` download CV

## Tasks
1. Usecases `AdminJobUsecase`, `AdminUserUsecase`, `AdminApplicationUsecase` with validation and status transition rules (document allowed transitions in code comments).
2. Repositories for the new queries. Cache invalidation on every job write.
3. Real RabbitMQ publisher (`jobboard.events` topic exchange, routing keys `application.created`, `application.status_changed`, `user.status_changed`, `job.created`) with reconnect logic, plus a lightweight consumer goroutine (`cmd/api` flag `--consumer` or separate `cmd/worker`) that logs events. Publish failures never fail the HTTP request.
4. Tests for usecases (permissions, self-delete guard, transitions), upload validation, and handler role checks. Update OpenAPI.

## Acceptance criteria
- [ ] Non-admin gets 403 on every admin route; anonymous gets 401.
- [ ] Admin can create a job, upload an attachment, publish it, and it appears in public listing (cache invalidated).
- [ ] Admin user list shows each user with their applied jobs and statuses; actions change state and emit events visible in worker logs / RabbitMQ management UI.
- [ ] `go test ./...` passes; lint clean.

## Verification
```
cd backend && go test ./... -cover && golangci-lint run
docker compose -f docker-compose.dev.yml up -d
# exercise the flow with curl or a REST client file docs/api-examples.http
```

## Definition of done
Update STATUS.md, commit `feat(backend): add admin management, uploads and event publishing`.
