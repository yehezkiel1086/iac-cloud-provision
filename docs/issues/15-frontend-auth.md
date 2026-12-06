---
id: "15"
title: "Frontend: auth pages + route protection"
milestone: "Phase 2: App"
labels: frontend, auth
depends: 14, 10
---


## Tasks
1. Pages `/register` and `/login` with react-hook-form + zod validation, error toasts, redirect after success (admin -> `/admin`, user -> `/jobs`).
2. Session strategy: Next.js route handlers (`/app/api/session/*`, not under `/api/v1`) that call the backend and store the JWT in an httpOnly, SameSite=Lax, Secure-when-HTTPS cookie; a server helper `getSession()`. Do NOT keep the token in localStorage.
   - Because nginx sends `/api/` to the backend, name the BFF routes `/app-session/*` (or configure nginx accordingly) to avoid collisions; record the final choice in `docs/architecture.md`.
3. `middleware.ts`: protect `/applications`, `/admin/*`; admin pages require role `admin`; redirect unauthenticated users to `/login?next=...`.
4. Auth context/hook `useSession`, header user menu with logout.
5. Unit tests for zod schemas (vitest) and one Playwright (or similar) smoke test of register -> login flow (can run against the local backend).

## Acceptance criteria
- [ ] Register + login + logout work against the local backend.
- [ ] Visiting `/admin` as a regular user shows 403/redirect; as anonymous redirects to login.
- [ ] Token not visible to client JS (`document.cookie` shows no JWT).

## Verification
```
cd frontend && npm run lint && npm run typecheck && npm run test && npm run build
```

## Definition of done
Post the verification summary as a comment on this issue, then commit `feat(frontend): add authentication flows`.
