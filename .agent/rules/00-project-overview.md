# Project Overview (always on)

Project: **jobboard-devops** – a job-listing web app provisioned locally on KVM/QEMU with OpenTofu and configured with Ansible. Portfolio project; quality, reproducibility and documentation matter more than feature count.

## Topology (2 VMs, libvirt NAT network `jobboard-net`, 10.10.10.0/24, DHCP off, static IPs via cloud-init)

| VM | Host | IP | Runs |
|----|------|----|------|
| VM1 | `edge` | 10.10.10.10 | nginx (reverse proxy), Next.js app under pm2 (port 3000, bound to 127.0.0.1), ufw |
| VM2 | `data` | 10.10.10.11 | Docker Compose: Go/Gin backend (8080), PostgreSQL (5432), Redis (6379), RabbitMQ (5672, mgmt 15672), ufw |

Traffic: Browser -> nginx:80 on VM1 -> `/` to Next.js 127.0.0.1:3000, `/api/` to backend 10.10.10.11:8080, `/uploads/` is NOT served directly (files are served by the backend after authorization).

## Stack
- IaC: OpenTofu (`tofu`) + `dmacvicar/libvirt` provider pinned to `~> 0.8`
- Config mgmt: Ansible (roles, FQCN modules, ansible-vault for secrets)
- OS: Ubuntu 22.04 cloud image (qcow2)
- Frontend: Next.js (App Router) + TypeScript + Tailwind + shadcn/ui, process manager pm2
- Backend: Go + Gin, clean architecture, JWT auth, golang-migrate, containerized
- Data: PostgreSQL 16, Redis 7 (cache job listings), RabbitMQ 3 (publish domain events, e.g. `application.created`, `application.status_changed`)

## Functional scope
- Auth: register, login, logout, me. Roles: `user`, `admin`.
- User: browse jobs, view job, apply for job (optional cover letter + CV upload), see own applications.
- Admin: CRUD job listings (including file attachments such as job description PDF), list users together with the jobs they applied to, and act on them: change application status (`pending`, `reviewed`, `accepted`, `rejected`), activate/deactivate a user, delete a user.

## Repo layout (target)
```
.
├── infra/
│   ├── opentofu/          # *.tf, config/cloud_init.yml.tftpl, config/network_config.yml.tftpl
│   └── ansible/           # ansible.cfg, inventory/, group_vars/, roles/, playbooks/site.yml
├── backend/               # Go/Gin, clean architecture, Dockerfile
├── frontend/              # Next.js
├── deploy/compose/        # docker-compose.yml template source (rendered by Ansible)
├── docs/                  # issues/ (seed files for GitHub issues), architecture.md, screenshots
├── Makefile
└── .agent/                # rules + workflows
```

## Working agreement
- The backlog lives in GitHub Issues (created by `scripts/create-github-issues.py`). Work ONE issue at a time with `/work-issue <number>`, or let `/next-issue` pick it.
- Never skip the Verification section. If you cannot verify (e.g. no KVM available), say so explicitly in the issue comment instead of claiming success.
