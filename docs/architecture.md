# Architecture

## 1. Infrastructure Topology

```mermaid
flowchart TB
  Host["KVM Host (10.10.10.1)"]
  subgraph Net["libvirt NAT Network: jobboard-net (10.10.10.0/24, DHCP off)"]
    subgraph Edge["VM1: jobboard-edge (10.10.10.10, 2 vCPU, 2 GB RAM, 15 GB disk)"]
      UFW1["ufw (allow 22 limit, 80, 443)"]
      Nginx["Nginx (:80)"]
      Next["Next.js Standalone (pm2, 127.0.0.1:3000)"]
      Nginx --> Next
    end
    subgraph Data["VM2: jobboard-data (10.10.10.11, 2 vCPU, 4 GB RAM, 30 GB disk)"]
      UFW2["ufw (allow 22 from 10.10.10.1 & 10.10.10.10; 8080 from 10.10.10.10)"]
      subgraph Compose["Docker Compose (jobboard_internal)"]
        API["Go/Gin API (10.10.10.11:8080)"]
        PG["PostgreSQL 16"]
        Redis["Redis 7"]
        RMQ["RabbitMQ 3.13 (mgmt 127.0.0.1:15672)"]
        API --> PG
        API --> Redis
        API --> RMQ
      end
    end
    Nginx -->|"/api/*"| API
  end
  Host -->|"HTTP :80"| Nginx
  Host -->|"SSH :22"| Edge
  Host -->|"SSH :22"| Data
```

## 2. Request & Auth Flow

```mermaid
sequenceDiagram
  participant B as Browser
  participant N as Nginx (VM1)
  participant F as Next.js BFF (VM1)
  participant G as Go API (VM2)
  participant D as Postgres / Redis

  B->>N: POST /app-session/login
  N->>F: Proxy /app-session/login
  F->>G: POST /api/v1/auth/login
  G->>D: Verify user + bcrypt
  G-->>F: 200 {access_token, user}
  F-->>B: 200 {user} + Set-Cookie: jobboard_token (HttpOnly, SameSite=Lax)

  B->>N: GET /api/v1/jobs?query=devops
  N->>G: Proxy /api/v1/jobs
  G->>D: Check Redis cache -> fallback Postgres
  G-->>B: 200 {items, total}
```

## 3. Backend Clean-Architecture Layers

```mermaid
flowchart LR
  Delivery["delivery/http<br/>(Gin handlers, DTOs, JWT middleware)"] --> Usecase["usecase<br/>(Auth, Job, Application, Admin, Seed, Health)"]
  Usecase --> Domain["domain<br/>(Entities, Errors, Repo & Service Interfaces)"]
  Repo["repository/postgres<br/>(pgxpool implementations)"] --> Domain
  Infra["infrastructure<br/>(JWT, bcrypt, Redis, RabbitMQ, LocalFileStorage)"] --> Domain
```

Inner layers (`domain`, `usecase`) never import frameworks (`gin`, `pgx`, `go-redis`, `amqp091-go`), enforced by `internal/domain/arch_test.go`.

## 4. Async Event Flow (RabbitMQ)

```mermaid
flowchart LR
  UC["Backend Usecases"] -->|"Publish (non-fatal on error)"| EX["Exchange: jobboard.events (topic)"]
  EX -->|"application.created"| Q["Queue: jobboard.events.logger"]
  EX -->|"application.status_changed"| Q
  EX -->|"user.status_changed"| Q
  EX -->|"job.created"| Q
  Q --> Consumer["--consumer goroutine (slog)"]
```

## 5. Network & Firewall Policy (`ufw`)

| VM | Port / Proto | Source | Action | Purpose |
|----|--------------|--------|--------|---------|
| `edge` (10.10.10.10) | `22/tcp` | Anywhere | `limit` | SSH (rate-limited) |
| `edge` (10.10.10.10) | `80/tcp` | Anywhere | `allow` | Nginx HTTP entrypoint |
| `edge` (10.10.10.10) | `443/tcp` | Anywhere | `allow` | Nginx HTTPS (when `nginx_tls_enabled: true`) |
| `data` (10.10.10.11) | `22/tcp` | `10.10.10.1`, `10.10.10.10` | `allow` | SSH from host & `edge` only |
| `data` (10.10.10.11) | `8080/tcp` | `10.10.10.10` | `allow` | Go backend API from `edge` only |
| `data` (10.10.10.11) | `5432, 6379, 5672` | — | Denied (not published) | Internal Docker network only |
| `data` (10.10.10.11) | `15672/tcp` | `127.0.0.1` | Localhost bind only | RabbitMQ management UI |

### Docker-vs-ufw Caveat & Mitigation

Docker inserts rules directly into the `DOCKER` iptables chain before `ufw`'s `INPUT` chain, meaning any port published on `0.0.0.0` bypasses `ufw`. This project mitigates it by:
1. Binding the backend port strictly to `10.10.10.11:8080:8080` in `docker-compose.yml.j2`.
2. Not publishing Postgres (`5432`), Redis (`6379`), or AMQP (`5672`) ports to the host at all (communicating only over `jobboard_internal`).
3. Providing an optional `ufw_manage_docker_user_chain: true` toggle in `roles/ufw` that configures `/etc/ufw/after.rules` `DOCKER-USER` filtering.

## 6. Secret Management (`ansible-vault`)

- Non-secret defaults live in `infra/ansible/group_vars/all/main.yml`, `edge.yml`, and `data.yml`.
- Secrets (`vault_db_password`, `vault_redis_password`, `vault_rabbitmq_user`, `vault_rabbitmq_password`, `vault_jwt_secret`, `vault_admin_seed_email`, `vault_admin_seed_password`) live in `infra/ansible/group_vars/all/vault.yml` (encrypted via `ansible-vault`).
- Only `vault.yml.example` is committed; `vault*.yml` and `.vault_pass` are git-ignored.

## 7. Backend Image Delivery (Without a Public Registry)

**Choice:** Build on the controller, export via `docker save | gzip`, copy to VM2 (`data`) with Ansible, and load into Docker via `community.docker.docker_image_load` (Option A).

- **No external registry dependency:** The local KVM environment (`10.10.10.0/24`) stays self-contained without needing Docker Hub credentials or running a separate registry container.
- **Fast, reproducible builds:** `task backend-image` builds the static Go binary once on the controller, tags it with the git short SHA (`backend_image_tag`), and produces a compressed tarball at `infra/ansible/.artifacts/jobboard-backend.tar.gz`.
- **Clean target VM:** VM2 (`data`) does not need Go toolchains or source code synced to it; it only runs the minimal Alpine runtime image.

## 8. Frontend Session Strategy (BFF `/app-session/*`)

Because Nginx routes all `/api/*` traffic directly to the Go backend on VM2 (`10.10.10.11:8080`), Next.js BFF authentication route handlers are mounted under `/app-session/*` (`/app-session/login`, `/app-session/register`, `/app-session/logout`, `/app-session/me`, `/app-session/proxy/*`) instead of `/api/session/*`.

- **No token in `localStorage`:** The BFF exchanges credentials with the Go backend (`BACKEND_API_URL`) and stores the JWT in an `httpOnly`, `SameSite=Lax`, `Secure`-when-HTTPS cookie (`jobboard_token`).
- **Route protection:** `src/middleware.ts` checks `jobboard_token` on `/applications` and `/admin/*`, redirecting anonymous requests to `/login?next=...` and non-admin users on `/admin/*` to `/forbidden`.
