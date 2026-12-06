---
description: ISSUE-05 Ansible Docker engine and compose plugin role
---

# ISSUE-05: Docker role

**Phase:** 1 Infra | **Depends on:** 03 | **Labels:** `infra`, `ansible`

## Goal
VM2 (`data`) has Docker Engine + Compose v2 installed from the official Docker apt repository.

## Tasks
1. Role `docker`: add Docker GPG key (`/etc/apt/keyrings/docker.asc`) and apt repo using `ansible.builtin.deb822_repository` or `apt_repository` with signed-by; install `docker-ce`, `docker-ce-cli`, `containerd.io`, `docker-buildx-plugin`, `docker-compose-plugin`; enable and start the service; add `ubuntu` to the `docker` group.
2. Configure `/etc/docker/daemon.json` (json-file log driver with `max-size: 10m`, `max-file: 3`) via template and a restart handler.
3. Install the Python Docker SDK needed by `community.docker` (via apt `python3-docker`).
4. Apply only to group `data` in `site.yml`.

## Acceptance criteria
- [ ] `docker version` and `docker compose version` work on VM2.
- [ ] `docker run --rm hello-world` succeeds.
- [ ] Idempotent re-run (`changed=0`).

## Verification
```
cd infra/ansible
ansible-playbook playbooks/site.yml --tags docker
ansible data -a "docker compose version"
ansible data -b -a "docker run --rm hello-world"
ansible-playbook playbooks/site.yml --tags docker   # changed=0
```

## Definition of done
Update STATUS.md, commit `feat(ansible): add docker role`.
