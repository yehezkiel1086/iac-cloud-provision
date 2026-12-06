---
description: ISSUE-18 End-to-end deployment: site.yml, Makefile pipeline and smoke tests
---

# ISSUE-18: End-to-end deploy

**Phase:** 3 Release | **Depends on:** 08, 13, 17 | **Labels:** `integration`

## Goal
From a clean machine state: `make up` provisions VMs, configures them, deploys backend and frontend, and a smoke test proves it works.

## Tasks
1. Finalize `playbooks/site.yml` with tags and ordering: `common` -> `ufw` -> (`docker` -> `data_stack`) on data -> (`nodejs` -> `frontend` -> `nginx`) on edge.
2. Makefile targets: `up` (tofu-apply -> inventory -> ansible-ping -> backend-image -> frontend-build -> deploy -> smoke), `down` (tofu-destroy, with confirmation), `redeploy-backend`, `redeploy-frontend`, `lint`, `test`.
3. `scripts/smoke-test.sh`: curl checks on `/healthz`, `/`, `/api/v1/health`; register a user, login, list jobs; login as seeded admin and create a job; exit non-zero on any failure with clear output.
4. Verify idempotency: running `make deploy` twice yields `changed=0` on the second run (excluding intentionally non-idempotent tasks; list them in STATUS.md).
5. Verify rebuild-from-scratch: `make down && make up` works (ask for confirmation before destroying).
6. Optional: GitHub Actions workflow `.github/workflows/ci.yml` running `tofu fmt/validate`, `ansible-lint`, `go test`, `npm run lint/test/build` (no KVM needed).

## Acceptance criteria
- [ ] `make up` succeeds end-to-end on the local machine.
- [ ] Smoke test passes.
- [ ] Second `make deploy` is idempotent.
- [ ] Browser walk-through from the host at `http://10.10.10.10` works for user and admin journeys.
- [ ] CI workflow (if added) is green.

## Verification
```
make lint test
make up
bash scripts/smoke-test.sh
make deploy   # expect changed=0 summary
```

## Definition of done
Update STATUS.md, commit `feat: end-to-end deployment pipeline`.
