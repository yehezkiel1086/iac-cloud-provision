# ADR 001: Split Provisioning (OpenTofu) and Configuration (Ansible)

- **Status:** Accepted
- **Context:** Provisioning local KVM VMs requires creating libvirt networks, storage volumes, cloud-init ISOs, and domains, followed by OS hardening, firewalling, Docker setup, and app deployment.
- **Decision:** Use **OpenTofu** (`dmacvicar/libvirt`) strictly for infrastructure lifecycle (network, volumes, cloud-init, VMs, inventory output) and **Ansible** for OS configuration and application deployment.
- **Consequences:**
  - Avoids fragile Terraform `remote-exec` / `local-exec` provisioners.
  - Configuration changes can be re-run idempotently via `task deploy` without touching VM state.
  - OpenTofu renders `infra/ansible/inventory/hosts.ini` directly as an output so Ansible always has current IPs.
