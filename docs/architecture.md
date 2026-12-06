# Architecture

## Backend Image Delivery (Without a Public Registry)

**Choice:** Build on the controller, export via `docker save | gzip`, copy to VM2 (`data`) with Ansible, and load into Docker via `community.docker.docker_image_load` (Option A).

### Why Option A
- **No external registry dependency:** The local KVM environment (`10.10.10.0/24`) stays self-contained without needing Docker Hub credentials or running a separate registry container.
- **Fast, reproducible builds:** `task backend-image` builds the static Go binary once on the controller, tags it with the git short SHA (`backend_image_tag`), and produces a small (~25–30 MB compressed) tarball at `infra/ansible/.artifacts/jobboard-backend.tar.gz`.
- **Clean target VM:** VM2 (`data`) does not need Go toolchains or source code synced to it; it only runs the minimal Alpine runtime image.

## Frontend Session Strategy (BFF `/app-session/*`)

Because Nginx routes all `/api/*` traffic directly to the Go backend on VM2 (`10.10.10.11:8080`), Next.js BFF authentication route handlers are mounted under `/app-session/*` (`/app-session/login`, `/app-session/register`, `/app-session/logout`, `/app-session/me`) instead of `/api/session/*`.

- **No token in `localStorage`:** The BFF exchanges credentials with the Go backend (`BACKEND_API_URL`) and stores the JWT in an `httpOnly`, `SameSite=Lax`, `Secure`-when-HTTPS cookie (`jobboard_token`).
- **Route protection:** `src/middleware.ts` checks `jobboard_token` on `/applications` and `/admin/*`, redirecting anonymous requests to `/login?next=...` and non-admin users on `/admin/*` to `/forbidden`.
