---
description: ISSUE-07 Ansible Node.js and pm2 runtime for the Next.js frontend
---

# ISSUE-07: Node.js + pm2 runtime on VM1

**Phase:** 1 Infra | **Depends on:** 03 | **Labels:** `infra`, `ansible`

## Goal
VM1 (`edge`) has Node.js LTS and pm2 ready, and a repeatable task to deploy a built Next.js standalone bundle.

## Tasks
1. Role `nodejs`: install Node.js 20 LTS from the NodeSource apt repo (signed-by, pinned major), install `pm2` globally via `community.general.npm`.
2. Role `frontend`:
   - Create `/opt/jobboard-frontend` owned by `ubuntu`.
   - Synchronize the build artifact from the controller (`frontend/.next/standalone`, `.next/static`, `public`) using `ansible.posix.synchronize` (or `unarchive` of a tarball produced by `make frontend-build`).
   - Template `ecosystem.config.js` (app name `jobboard-web`, script `server.js`, env `PORT=3000`, `HOSTNAME=127.0.0.1`, `NODE_ENV=production`, `NEXT_PUBLIC_API_BASE_URL=/api/v1`).
   - Start/reload via `pm2 startOrReload ecosystem.config.js --update-env` (use `command` with `changed_when` based on output) and run `pm2 save`.
   - Enable pm2 on boot: `pm2 startup systemd -u ubuntu --hp /home/ubuntu` handled idempotently (use `creates:` on the generated systemd unit).
3. Until the real app exists (ISSUE-14), support a fallback: if the build directory is missing, deploy a tiny placeholder `server.js` (Node http server returning "frontend placeholder") so the pipeline is testable.
4. Makefile: `frontend-build` target (`npm ci && npm run build` + package tarball).

## Acceptance criteria
- [ ] `pm2 status` on VM1 shows `jobboard-web` online.
- [ ] `curl -s http://127.0.0.1:3000` on VM1 returns the placeholder/app.
- [ ] After `sudo reboot` of VM1, pm2 restores the process automatically.
- [ ] Re-run `changed=0` (when artifact unchanged).

## Verification
```
cd infra/ansible
ansible-playbook playbooks/site.yml --tags nodejs,frontend
ansible edge -a "pm2 status"
ansible edge -a "curl -s http://127.0.0.1:3000"
```

## Definition of done
Update STATUS.md, commit `feat(ansible): add nodejs, pm2 and frontend deploy roles`.
