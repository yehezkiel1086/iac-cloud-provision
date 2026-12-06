---
description: ISSUE-10 Backend authentication: register, login, JWT and role middleware
---

# ISSUE-10: Backend auth

**Phase:** 2 App | **Depends on:** 09 | **Labels:** `backend`, `auth`

## Goal
Users can register and log in; endpoints can be protected by role.

## Endpoints
- `POST /api/v1/auth/register` {name, email, password} -> 201 (role always `user`)
- `POST /api/v1/auth/login` {email, password} -> 200 {access_token, expires_in, user}
- `GET  /api/v1/auth/me` (auth) -> current user
- Inactive users (`is_active=false`) cannot log in (403).

## Tasks
1. Usecase `AuthUsecase` (Register, Login, Me) with domain errors (`ErrEmailTaken`, `ErrInvalidCredentials`, `ErrUserInactive`).
2. Postgres `UserRepository` implementation (Create, GetByEmail, GetByID).
3. bcrypt hasher and JWT service (HS256, claims: sub, role, exp).
4. Gin middleware `AuthRequired` and `RequireRole`, central error-to-HTTP mapper, DTOs with validation (email format, password >= 8 chars).
5. Unit tests (table-driven, mocked repo) for the usecase; handler tests with `httptest`.
6. Update `api/openapi.yaml`.

## Acceptance criteria
- [ ] Register -> login -> me works with curl.
- [ ] Duplicate email returns 409; wrong password returns 401 without revealing which field is wrong.
- [ ] A user token cannot access an admin-only test route (403).
- [ ] `go test ./...` passes with usecase coverage >= 60%.

## Verification
```
cd backend && go test ./... -cover
curl -s -X POST localhost:8080/api/v1/auth/register -H "Content-Type: application/json" -d "{\"name\":\"A\",\"email\":\"a@x.io\",\"password\":\"password123\"}"
curl -s -X POST localhost:8080/api/v1/auth/login -H "Content-Type: application/json" -d "{\"email\":\"a@x.io\",\"password\":\"password123\"}"
```

## Definition of done
Update STATUS.md, commit `feat(backend): add authentication and role middleware`.
