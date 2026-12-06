---
description: ISSUE-04 Ansible ufw firewall role with per-host rules
---

# ISSUE-04: ufw firewall role

**Phase:** 1 Infra | **Depends on:** 03 | **Labels:** `infra`, `ansible`, `security`

## Goal
Both VMs run ufw with a deny-by-default policy and only the required ports open, defined as data.

## Tasks
1. Role `ufw` using `community.general.ufw`: install, set default incoming=deny / outgoing=allow, apply a list variable `ufw_rules` (port, proto, from_ip, comment, rule=allow|limit), enable logging `low`, enable ufw LAST (after SSH rule) so the session is not cut off.
2. `group_vars/edge.yml`: allow 22/tcp (limit), 80/tcp, 443/tcp from anywhere.
3. `group_vars/data.yml`: allow 22/tcp from `10.10.10.1` and `10.10.10.10`; allow 8080/tcp from `10.10.10.10` only. No rules for 5432/6379/5672/15672.
4. Add a task that writes a short summary (`ufw status verbose`) to a debug message.
5. Add the role to `site.yml` for both groups, running after `common`.
6. Add a note in the role README about the Docker-bypasses-ufw caveat and how this project mitigates it (publish only needed ports bound to a specific IP; internal services use a Docker network without published ports). If feasible, add a role task that sets `DOCKER-USER` chain rules via `/etc/ufw/after.rules` template so published container ports are filtered too; keep it behind `ufw_manage_docker_user_chain: false` by default.

## Acceptance criteria
- [ ] `ufw status verbose` on each VM matches the intended rules.
- [ ] From the host: `nc -zv 10.10.10.10 80` and `22` succeed (once nginx exists, 80 answers; for now just check the rule list). `nc -zv 10.10.10.11 5432` fails/times out.
- [ ] Idempotent: second run `changed=0`.

## Verification
```
cd infra/ansible
ansible-playbook playbooks/site.yml --tags ufw
ansible-playbook playbooks/site.yml --tags ufw   # changed=0
ansible all -b -m command -a "ufw status verbose"
nc -zv -w2 10.10.10.11 5432 || echo "closed as expected"
```

## Definition of done
Update STATUS.md, commit `feat(ansible): add ufw role`.
