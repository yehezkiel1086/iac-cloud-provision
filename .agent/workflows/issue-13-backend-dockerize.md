---
description: ISSUE-13 Dockerize backend and enable it in the data-stack compose on VM2
---

# ISSUE-13: Dockerize backend + deploy on VM2

**Phase:** 2 App | **Depends on:** 12, 06 | **Labels:** `backend`, `docker`, `ansible`

## Goal
The backend ships as a small, non-root container image and is deployed by Ansible next to Postgres/Redis/RabbitMQ.

## Tasks
1. `backend/Dockerfile`: multi-stage (golang builder -> distroless or alpine), static binary (`CGO_ENABLED=0`), non-root user, `HEALTHCHECK` hitting `/api/v1/health` (or a tiny `healthcheck` subcommand), `.dockerignore`.
2. Image delivery without a public registry: choose ONE and document the choice in `docs/architecture.md`:
   - (a) build on the controller, `docker save | gzip`, copy with Ansible and `community.docker.docker_image_load`, or
   - (b) rsync the source to VM2 and `community.docker.docker_image` build there, or
   - (c) local registry container.
   Default to (a).
3. Extend role `data_stack`: enable the `backend` service in the compose template, env from vault (`DATABASE_URL`, `REDIS_*`, `RABBITMQ_URL`, `JWT_SECRET`, admin seed), uploads named volume mounted at `/data/uploads`, port published as `10.10.10.11:8080:8080`, `depends_on` healthy services, `restart: unless-stopped`.
4. Makefile: `backend-image` target.
5. Ansible variable `backend_image_tag` (git short SHA).

## Acceptance criteria
- [ ] `docker images` shows the backend image < 50 MB (alpine/distroless).
- [ ] Container runs as non-root (`docker exec ... id`).
- [ ] From VM1: `curl http://10.10.10.11:8080/api/v1/health` -> all ok. From the host directly: blocked by ufw (except allowed rule) - verify and document the result.
- [ ] Through nginx: `curl http://10.10.10.10/api/v1/health` -> ok.
- [ ] Uploads persist across `docker compose restart backend`.

## Verification
```
make backend-image
cd infra/ansible && ansible-playbook playbooks/site.yml --tags data_stack
ansible edge -a "curl -s http://10.10.10.11:8080/api/v1/health"
curl -s http://10.10.10.10/api/v1/health
ansible data -a "docker exec jobboard-backend-1 id"
```

## Definition of done
Update STATUS.md, commit `feat(deploy): containerize backend and deploy via compose`.
