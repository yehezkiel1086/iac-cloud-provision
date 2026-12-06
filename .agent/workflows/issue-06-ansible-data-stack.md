---
description: ISSUE-06 Deploy Postgres, Redis and RabbitMQ with Docker Compose via Ansible
---

# ISSUE-06: Data stack via Docker Compose

**Phase:** 1 Infra | **Depends on:** 04, 05 | **Labels:** `infra`, `ansible`, `docker`

## Goal
Ansible renders and runs a Compose project on VM2 with PostgreSQL, Redis and RabbitMQ (backend service is added in ISSUE-13).

## Tasks
1. Role `data_stack`: create `/opt/jobboard` (owner `ubuntu`), render `docker-compose.yml.j2` and `.env.j2` (mode 0600, from vault variables), then run `community.docker.docker_compose_v2` with `state: present`, `pull: missing`.
2. Compose services (pinned tags, e.g. `postgres:16-alpine`, `redis:7-alpine`, `rabbitmq:3.13-management-alpine`):
   - `postgres`: named volume, healthcheck `pg_isready`, env from `.env`.
   - `redis`: `--requirepass`, appendonly yes, named volume, healthcheck.
   - `rabbitmq`: default user/pass from `.env`, named volume, healthcheck `rabbitmq-diagnostics -q ping`. Management UI NOT published externally (publish to `127.0.0.1:15672` only).
   - Internal network `jobboard_internal`. No published ports for postgres/redis/rabbitmq.
   - `restart: unless-stopped`, resource-friendly settings for a small VM.
3. Include a commented-out `backend` service block with the final shape (image, env, ports `10.10.10.11:8080:8080`, `depends_on` healthy, uploads volume) to be enabled in ISSUE-13.
4. Role handler to re-run compose on template change; a `data_stack_backup` task file (optional): `pg_dump` to `/opt/jobboard/backups` via cron.
5. Add to `site.yml` for group `data` (after `docker`).

## Acceptance criteria
- [ ] `docker compose ps` shows all services `healthy`.
- [ ] `psql` login works from inside the postgres container; `redis-cli -a ... ping` returns PONG; `rabbitmqctl status` OK.
- [ ] Ports 5432/6379/5672 are not reachable from the host or from VM1.
- [ ] `.env` is 0600 and not in git. Re-run `changed=0`.

## Verification
```
cd infra/ansible
ansible-playbook playbooks/site.yml --tags data_stack
ansible data -a "docker compose -f /opt/jobboard/docker-compose.yml ps"
ansible data -m shell -a "docker exec jobboard-postgres-1 pg_isready"
nc -zv -w2 10.10.10.11 5432 || echo "closed as expected"
ansible-playbook playbooks/site.yml --tags data_stack   # changed=0
```

## Definition of done
Update STATUS.md, commit `feat(ansible): deploy data stack with docker compose`.
