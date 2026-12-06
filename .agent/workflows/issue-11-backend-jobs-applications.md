---
description: ISSUE-11 Backend public job listings and user job applications
---

# ISSUE-11: Jobs + applications (user side)

**Phase:** 2 App | **Depends on:** 10 | **Labels:** `backend`

## Endpoints
- `GET  /api/v1/jobs?query=&location=&type=&page=&page_size=` (public; only published jobs)
- `GET  /api/v1/jobs/:id` (public; includes attachment metadata)
- `POST /api/v1/jobs/:id/apply` (auth, role `user`) multipart: `cover_letter` (text), `cv` (file, optional pdf/doc/docx <= MAX_UPLOAD_MB)
- `GET  /api/v1/me/applications` (auth) -> own applications with job summary and status
- `DELETE /api/v1/me/applications/:id` (auth) -> withdraw while status is `pending`

## Tasks
1. Usecases `JobUsecase` (List, Get) and `ApplicationUsecase` (Apply, ListMine, Withdraw); rules: one application per user per job (409), cannot apply to unpublished job (404).
2. Repositories: `JobRepository` (filtering + pagination, ILIKE search) and `ApplicationRepository`.
3. `FileStorage` local-disk implementation under `UPLOAD_DIR` (UUID stored names, extension + MIME sniffing, size limit, path traversal safe).
4. Redis cache decorator for `JobRepository` list/detail (TTL 60s, key includes query params) - implement behind the `Cache` interface; gracefully degrade if Redis is down.
5. Publish `application.created` event through `EventPublisher` (RabbitMQ implementation can be a stub logging publisher until ISSUE-12; keep the interface stable).
6. Tests: usecase unit tests (duplicate application, unpublished job), file validation tests, handler tests. Update OpenAPI.

## Acceptance criteria
- [ ] Anonymous user can list/search jobs; cannot apply (401).
- [ ] A user can apply once, see it under `/me/applications`, and withdraw it while pending.
- [ ] Oversized or disallowed file types are rejected (413/415 or 400 with clear message).
- [ ] Cache hit visible in logs on second identical list request.

## Verification
```
cd backend && go test ./... -cover
# manual curl flow documented in docs/api-examples.md (create this file)
```

## Definition of done
Update STATUS.md, commit `feat(backend): add job listings and applications`.
