## Frontend Session Strategy (BFF `/app-session/*`)

Because Nginx routes all `/api/*` traffic directly to the Go backend on VM2 (`10.10.10.11:8080`), Next.js BFF authentication route handlers are mounted under `/app-session/*` (`/app-session/login`, `/app-session/register`, `/app-session/logout`, `/app-session/me`) instead of `/api/session/*`.

- **No token in `localStorage`:** The BFF exchanges credentials with the Go backend (`BACKEND_API_URL`) and stores the JWT in an `httpOnly`, `SameSite=Lax`, `Secure`-when-HTTPS cookie (`jobboard_token`).
- **Route protection:** `src/middleware.ts` checks `jobboard_token` on `/applications` and `/admin/*`, redirecting anonymous requests to `/login?next=...` and non-admin users on `/admin/*` to `/forbidden`.
