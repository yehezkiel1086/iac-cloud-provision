# IaC Conventions (OpenTofu + Ansible)

## OpenTofu
- Use `tofu`, never `terraform`. Run `tofu fmt -recursive` and `tofu validate` before declaring done.
- Pin provider versions. Declare all inputs in `variables.tf` with `description` and `type`; expose useful `outputs.tf` (VM names, IPs, a generated Ansible inventory).
- Do NOT use the deprecated `template_file` data source; use the built-in `templatefile()` function.
- Do NOT download the base image with `null_resource` + `wget`; set `source` on `libvirt_volume` to the image URL (or a local path variable).
- Use a dedicated `libvirt_network` (NAT, DHCP off) and static IPs via cloud-init network config.
- SSH access is key-only. The public key comes from a variable (`ssh_public_key_path`); never hardcode keys or passwords.
- `terraform.tfvars`, `*.tfstate*`, `.terraform/` are git-ignored. Commit a `terraform.tfvars.example`.
- `tofu apply` / `tofu destroy` against the local libvirt are allowed only after showing the `tofu plan` summary. Never run `destroy` unless the issue says so.

## Ansible
- Structure: `roles/<role>/{tasks,handlers,defaults,templates,files,meta}`; a single entry playbook `playbooks/site.yml`.
- Fully-qualified collection names (`ansible.builtin.apt`, `community.docker.docker_compose_v2`, `community.general.ufw`, ...). Collections listed in `requirements.yml`.
- Idempotency is mandatory: a second run must report `changed=0`. Avoid `command`/`shell` unless there is no module; if used, add `creates:` / `changed_when:`.
- Secrets live in `group_vars/all/vault.yml` (ansible-vault encrypted). Commit only `vault.yml.example`. Variables: prefix by role (`nginx_*`, `pm2_*`, ...).
- Run `ansible-lint` and `ansible-playbook --syntax-check` before declaring done.
- Handlers for service restarts; do not restart services in tasks.
- No `host_key_checking = False`. Use `ssh-keyscan` or `StrictHostKeyChecking=accept-new` in `ansible.cfg` ssh_args.
- Do not use PPAs or `latest` image tags; pin versions in defaults.

## Firewall policy (ufw)
- Default deny incoming, allow outgoing.
- VM1 `edge`: allow 22 (limit), 80, 443 from anywhere.
- VM2 `data`: allow 22 only from the libvirt host (10.10.10.1) and VM1; allow 8080 only from VM1. Postgres/Redis/RabbitMQ ports are NOT exposed beyond the Docker network (publish them to 127.0.0.1 only if needed for debugging).
- Note: Docker bypasses ufw for published ports. Backend port 8080 must be published on `10.10.10.11:8080` only, and the DB/queue services must not publish ports at all. Document this in `docs/architecture.md`.
