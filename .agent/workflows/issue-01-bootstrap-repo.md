---
description: ISSUE-01 Bootstrap repository structure, tooling and Makefile
---

# ISSUE-01: Bootstrap repository

**Phase:** 1 Infra | **Depends on:** none | **Labels:** `setup`

## Goal
Create the monorepo skeleton so later issues have a place to land.

## Tasks
1. Create the folder layout from rule `00-project-overview.md` (empty dirs with `.gitkeep`).
2. Add `.gitignore` (tfstate, `.terraform/`, `*.tfvars` except `*.example`, `.env`, `vault*.yml` except `*.example`, `node_modules`, `.next`, Go build output, `.vault_pass`).
3. Add `Makefile` with placeholder targets: `tofu-plan`, `tofu-apply`, `tofu-destroy`, `inventory`, `ansible-ping`, `deploy`, `lint`, `test`, `smoke`. Each prints a TODO for now except `lint` which runs available linters.
4. Add `infra/ansible/requirements.yml` with collections: `ansible.posix`, `community.general`, `community.docker`.
5. Add `.editorconfig`, `.pre-commit-config.yaml` (tofu fmt, yamllint, ansible-lint, gitleaks if available) and a minimal `README.md` (title, one-paragraph summary, architecture TODO).
6. Add a `scripts/check-prereqs.sh` that verifies: `tofu`, `ansible`, `ansible-lint`, `virsh`, `qemu-img`, `docker`, `go`, `node`, `kvm` access (`/dev/kvm`), libvirt group membership. It prints a table of OK/MISSING and exits non-zero if something required is missing.

## Acceptance criteria
- [ ] Tree matches the target layout.
- [ ] `scripts/check-prereqs.sh` runs and reports clearly.
- [ ] `make lint` does not crash on the empty repo.
- [ ] No secrets or state files tracked.

## Verification
```
bash scripts/check-prereqs.sh
make lint
git status --short
```

## Definition of done
Update STATUS.md, commit `chore: bootstrap repository`.
