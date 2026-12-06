---
description: ISSUE-08 Ansible nginx reverse proxy to frontend and backend
---

# ISSUE-08: nginx reverse proxy

**Phase:** 1 Infra | **Depends on:** 04, 07 | **Labels:** `infra`, `ansible`, `nginx`

## Goal
nginx on VM1 is the only public entrypoint: `/` -> Next.js, `/api/` -> backend on VM2.

## Tasks
1. Role `nginx`: install from apt, remove the default site, template `/etc/nginx/sites-available/jobboard.conf` and symlink it into `sites-enabled`; validate with `nginx -t` (use `validate:` where applicable) and reload via handler.
2. Server config:
   - `upstream frontend { server 127.0.0.1:3000; keepalive 16; }`
   - `upstream backend { server 10.10.10.11:8080; keepalive 16; }` (IP from inventory variable, not hardcoded).
   - `location /` proxy to frontend with `Host`, `X-Real-IP`, `X-Forwarded-For`, `X-Forwarded-Proto`, WebSocket upgrade headers.
   - `location /api/` proxy to backend (preserve path), `client_max_body_size 10m` (for CV/job file uploads), sane timeouts.
   - `location = /healthz` returning 200 from nginx itself.
   - Security headers (`X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`), `server_tokens off`, gzip on.
   - Rate limiting: `limit_req_zone` for `/api/v1/auth/` (e.g. 5 r/s burst 10).
   - JSON access log format optional.
3. Optional (variable `nginx_tls_enabled`, default false): self-signed certificate generation with `community.crypto` and an HTTP->HTTPS redirect; open 443 already handled by ufw.
4. Add to `site.yml` for group `edge`.

## Acceptance criteria
- [ ] `curl -i http://10.10.10.10/healthz` -> 200.
- [ ] `curl -i http://10.10.10.10/` -> frontend response.
- [ ] `curl -i http://10.10.10.10/api/v1/health` -> reaches backend (502 is acceptable only before ISSUE-13; record this in STATUS).
- [ ] `nginx -t` passes; re-run `changed=0`.
- [ ] Port 3000 on VM1 is not reachable from the host (bound to 127.0.0.1 + ufw).

## Verification
```
cd infra/ansible
ansible-playbook playbooks/site.yml --tags nginx
curl -i http://10.10.10.10/healthz
curl -i http://10.10.10.10/
curl -i http://10.10.10.10/api/v1/health
nc -zv -w2 10.10.10.10 3000 || echo "closed as expected"
ansible-playbook playbooks/site.yml --tags nginx   # changed=0
```

## Definition of done
Update STATUS.md, commit `feat(ansible): add nginx reverse proxy role`.
