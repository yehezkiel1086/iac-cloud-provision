---
description: ISSUE-03 Ansible skeleton, inventory, vault and common role
---

# ISSUE-03: Ansible base

**Phase:** 1 Infra | **Depends on:** 02 | **Labels:** `infra`, `ansible`

## Goal
Ansible can reach both VMs and applies a common baseline.

## Tasks (in `infra/ansible/`)
1. `ansible.cfg`: inventory `inventory/hosts.ini`, `remote_user = ubuntu`, `host_key_checking = True` with `ssh_args = -o StrictHostKeyChecking=accept-new`, `roles_path = roles`, `interpreter_python = auto_silent`, `retry_files_enabled = False`.
2. Inventory: use the generated `inventory/hosts.ini` (groups `edge`, `data`, parent group `jobboard`). Add `group_vars/all/main.yml` (non-secret) and `group_vars/all/vault.yml.example` (db password, redis password, rabbitmq user/password, jwt secret, admin seed email/password). Document `ansible-vault create` usage and `.vault_pass` (git-ignored).
3. Role `common`: set timezone, install base packages (`curl`, `ca-certificates`, `unzip`, `htop`, `fail2ban`, `unattended-upgrades`), enable unattended security upgrades, harden sshd (`PermitRootLogin no`, `PasswordAuthentication no`) via `lineinfile`/template with validation and a handler, ensure `qemu-guest-agent` is running.
4. `playbooks/site.yml` skeleton importing plays per host group (empty roles to be added by later issues); `playbooks/common.yml` applying `common` to all.
5. Makefile: `ansible-ping`, `deploy` (runs `site.yml`).
6. Add `.ansible-lint` and `.yamllint`.

## Acceptance criteria
- [ ] `ansible all -m ping` returns pong for both hosts.
- [ ] `ansible-playbook playbooks/common.yml` succeeds; the second run reports `changed=0`.
- [ ] `ansible-lint` passes (no errors).
- [ ] SSH password auth is disabled and key login still works.

## Verification
```
cd infra/ansible
ansible-galaxy collection install -r requirements.yml
ansible all -m ping
ansible-playbook playbooks/common.yml --syntax-check
ansible-playbook playbooks/common.yml
ansible-playbook playbooks/common.yml   # expect changed=0
ansible-lint
```

## Definition of done
Update STATUS.md, commit `feat(ansible): add base inventory, vault layout and common role`.
