---
description: ISSUE-19 Portfolio-ready documentation, diagrams and screenshots
---

# ISSUE-19: Portfolio documentation

**Phase:** 3 Release | **Depends on:** 18 | **Labels:** `docs`

## Tasks
1. `README.md`: project pitch, feature list, tech stack badges, architecture diagram, quickstart (`make up`), demo credentials (seed admin documented as dev-only), repo tour, what I learned / design decisions.
2. `docs/architecture.md`: Mermaid diagrams (infra topology, request flow, backend clean-architecture layers, event flow via RabbitMQ), network/firewall table, the Docker-vs-ufw caveat and mitigation, secret management with ansible-vault, image delivery choice.
3. `docs/runbook.md`: common ops (redeploy backend/frontend, view logs, pm2 and compose commands, backup/restore Postgres, rotate secrets, destroy and recreate).
4. `docs/screenshots/`: placeholders list plus instructions of which screens to capture (login, jobs, apply, admin jobs, admin users, `virsh list`, `ansible-playbook` recap, `ufw status`). Reference them in the README (if images cannot be captured by the agent, leave clearly marked TODO placeholders).
5. `docs/decisions/` with 3 short ADRs: why OpenTofu + Ansible split, why 2 VMs, why backend in Docker but frontend on pm2.
6. Include a "Known limitations / next steps" section (TLS with real certs, CI/CD, monitoring with Prometheus/Grafana, multi-host, object storage for uploads).
7. Final repo hygiene: remove dead code, ensure `.gitignore`, run secret scan, tag `v1.0.0`.

## Acceptance criteria
- [ ] A new reader can run the project by following the README only.
- [ ] All Mermaid diagrams render on GitHub.
- [ ] No secrets in the repo history (`gitleaks detect` clean if available).

## Verification
```
gitleaks detect --no-banner || true
make lint
```

## Definition of done
Update STATUS.md, commit `docs: portfolio documentation`, create tag `v1.0.0`.
