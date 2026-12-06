# IaC Cloud Provision: Job Board

![OpenTofu](https://img.shields.io/badge/OpenTofu-1.8%2B-purple)
![Ansible](https://img.shields.io/badge/Ansible-2.15%2B-red)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8)
![Next.js](https://img.shields.io/badge/Next.js-16-black)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-336791)
![Redis](https://img.shields.io/badge/Redis-7-DC382D)
![RabbitMQ](https://img.shields.io/badge/RabbitMQ-3.13-FF6600)

A full-stack job-listing platform provisioned end-to-end on local KVM/QEMU virtual machines using **OpenTofu** and **Ansible**, built to demonstrate production-minded infrastructure-as-code, network segmentation, clean architecture, and reproducible deployment.

## Features

- **Automated Infrastructure & Provisioning:** Isolated libvirt NAT network (`10.10.10.0/24`, DHCP off, static IPs via cloud-init), two Ubuntu 22.04 KVM VMs (`edge` and `data`), and idempotent Ansible roles (`common`, `ufw`, `docker`, `data_stack`, `nodejs`, `frontend`, `nginx`).
- **Security & Network Segmentation:** Deny-by-default `ufw` on both VMs, SSH key-only login, Nginx rate-limiting on auth endpoints, `httpOnly` BFF session cookies, and private Docker networking for Postgres/Redis/RabbitMQ.
- **User Job Board:** Register, log in, search/filter published jobs (URL-synced + Redis-cached), view attachments, apply with cover letter + CV upload (`.pdf`/`.doc`/`.docx`), and withdraw pending applications.
- **Admin Dashboard:** Overview metrics, job CRUD + publish toggle + attachment uploads, user list with batched application summaries (no N+1), application status transitions (`pending` -> `reviewed` -> `accepted`/`rejected`), CV downloads, and RabbitMQ async event publishing.

## Architecture

```mermaid
flowchart LR
  User["Browser / Host"] -->|":80 HTTP"| Nginx["VM1 edge (10.10.10.10)<br/>Nginx Reverse Proxy + ufw"]
  Nginx -->|"/"| Next["Next.js Standalone<br/>pm2 (127.0.0.1:3000)"]
  Nginx -->|"/api/*"| GoAPI["VM2 data (10.10.10.11:8080)<br/>Go/Gin Backend Container"]
  Next -->|"/app-session/* BFF"| GoAPI
  subgraph Docker["VM2 Internal Docker Network (jobboard_internal)"]
    GoAPI --> PG["PostgreSQL 16"]
    GoAPI --> Redis["Redis 7 (Cache)"]
    GoAPI --> RMQ["RabbitMQ 3.13 (Events)"]
  end
```

See [docs/architecture.md](docs/architecture.md) for detailed topology, request/event flows, firewall tables, and security trade-offs.

## Quickstart

### 1. Prerequisites

On a Linux host with KVM enabled (`/dev/kvm`), verify required tools (`tofu`, `ansible`, `ansible-lint`, `virsh`, `qemu-img`, `docker`, `go`, `node`, `task`):

```bash
bash scripts/check-prereqs.sh
```

### 2. Configure Variables & Secrets

```bash
cp infra/opentofu/terraform.tfvars.example infra/opentofu/terraform.tfvars
# Edit ssh_public_key_path or storage_pool if needed

cp infra/ansible/group_vars/all/vault.yml.example infra/ansible/group_vars/all/vault.yml
ansible-vault encrypt infra/ansible/group_vars/all/vault.yml
# Or create infra/ansible/.vault_pass (git-ignored) and pass --vault-password-file
```

### 3. Provision, Build, Deploy & Smoke Test

```bash
ansible-galaxy collection install -r infra/ansible/requirements.yml
task up
```

`task up` runs:
`tofu-apply` -> `inventory` -> `ansible-ping` -> `backend-image` -> `frontend-build` -> `deploy` -> `smoke`.

Once complete, open `http://10.10.10.10` in your browser.

### Demo Credentials (Dev-Only)

When seeded via `vault_admin_seed_email` / `vault_admin_seed_password` (default example in `vault.yml.example`):

- **Admin email:** `admin@jobboard.local`
- **Admin password:** `change-me-admin-password` _(override in `vault.yml` for any non-local environment)_

Regular users can self-register at `http://10.10.10.10/register`.

## Repository Tour

- [infra/opentofu/](infra/opentofu/) — Libvirt network, base/VM volumes, cloud-init templates, domains, and generated Ansible inventory.
- [infra/ansible/](infra/ansible/) — `ansible.cfg`, `group_vars/`, `playbooks/site.yml`, and roles (`common`, `ufw`, `docker`, `data_stack`, `nodejs`, `frontend`, `nginx`).
- [backend/](backend/) — Go/Gin REST API (`cmd/api`, `internal/{domain,usecase,delivery,repository,infrastructure,config}`, `migrations/`, `Dockerfile`, `api/openapi.yaml`).
- [frontend/](frontend/) — Next.js App Router + TypeScript + Tailwind + shadcn/ui + `/app-session/*` BFF + `ecosystem.config.js`.
- [scripts/](scripts/) — `check-prereqs.sh` and `smoke-test.sh`.
- [docs/](docs/) — [architecture.md](docs/architecture.md), [runbook.md](docs/runbook.md), [api-examples.md](docs/api-examples.md), [decisions/](docs/decisions/), and [screenshots/](docs/screenshots/README.md).
- [Taskfile.yml](Taskfile.yml) — Unified task runner (`up`, `down`, `deploy`, `redeploy-backend`, `redeploy-frontend`, `lint`, `test`, `smoke`).

## Design Decisions & What I Learned

- **OpenTofu + Ansible separation:** Keeping VM lifecycle in OpenTofu and OS/service configuration in Ansible avoids fragile `remote-exec` provisioners ([ADR 001](docs/decisions/001-opentofu-ansible-split.md)).
- **Two-VM topology (`edge` vs `data`):** Mirrors real-world DMZ/private-tier isolation with strict `ufw` rules between VM1 and VM2 ([ADR 002](docs/decisions/002-two-vm-topology.md)).
- **Docker for backend vs pm2 for frontend:** Containerizing the Go backend + data stack keeps DB/cache/broker dependencies isolated, while running Next.js standalone under pm2 on `edge` simplifies reverse proxying ([ADR 003](docs/decisions/003-backend-docker-frontend-pm2.md)).
- **Docker vs ufw caveat:** Docker's `DOCKER` iptables chain bypasses `ufw` for `0.0.0.0`-published ports; binding the backend strictly to `10.10.10.11:8080` and keeping Postgres/Redis/RabbitMQ unexposed prevents accidental exposure.

## Screenshots

> **TODO:** Capture live screenshots on the KVM host following [docs/screenshots/README.md](docs/screenshots/README.md) and place them in `docs/screenshots/`:
>
> - `login.png` — Login page
> - `jobs.png` — Public job board with search & filters
> - `apply.png` — Job detail & CV application dialog
> - `admin-jobs.png` — Admin jobs management table
> - `admin-users.png` — Admin users & application review
> - `virsh-list.png` — `virsh list --all` output
> - `ansible-recap.png` — `ansible-playbook playbooks/site.yml` idempotent recap
> - `ufw-status.png` — `ufw status verbose` on `edge` and `data`

## Known Limitations & Next Steps

- **TLS Certificates:** Currently serves plain HTTP on port 80 (`nginx_tls_enabled: false`); next step is automated TLS via Let's Encrypt or an internal CA.
- **Observability:** Structured JSON logs are emitted by Nginx and Go (`slog`), but centralized log aggregation (Loki) and metrics/dashboards (Prometheus + Grafana) are not yet wired.
- **Object Storage:** Uploaded CVs and job attachments are stored on a local Docker volume (`/data/uploads`); multi-host scaling would require S3/MinIO object storage.
- **Single-Host KVM:** Designed for a single local hypervisor; multi-host HA would require externalized state (e.g., S3 backend for OpenTofu) and managed/clustered Postgres.
