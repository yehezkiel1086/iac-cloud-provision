---
description: ISSUE-02 Provision libvirt network and 2 Ubuntu VMs with OpenTofu
---

# ISSUE-02: OpenTofu – libvirt network + 2 VMs

**Phase:** 1 Infra | **Depends on:** 01 | **Labels:** `infra`, `opentofu`

## Goal
`tofu apply` creates an isolated NAT network and two Ubuntu 22.04 VMs (`edge`, `data`) reachable over SSH with key auth and static IPs. This improves on a basic libvirt example by using static IPs, `templatefile()`, and no `null_resource` downloads.

## Design
| VM | name | IP | vCPU | RAM | disk |
|----|------|----|------|-----|------|
| edge | `jobboard-edge` | 10.10.10.10 | 2 | 2048 MB | 15 GB |
| data | `jobboard-data` | 10.10.10.11 | 2 | 4096 MB | 30 GB |

## Tasks (in `infra/opentofu/`)
1. `versions.tf`: required `opentofu >= 1.6`, provider `dmacvicar/libvirt` `~> 0.8`.
2. `providers.tf`: `uri = var.libvirt_uri` (default `qemu:///system`).
3. `variables.tf`: `libvirt_uri`, `storage_pool` (default `default`), `ubuntu_image_url` (Ubuntu 22.04 jammy cloud image), `ssh_public_key_path`, `admin_user` (default `ubuntu`), `network_cidr` (default `10.10.10.0/24`), and a `vms` map(object) with name, ip, vcpu, memory, disk_gb.
4. `network.tf`: `libvirt_network` `jobboard-net`, mode `nat`, `dhcp { enabled = false }`, autostart true.
5. `volumes.tf`: one `libvirt_volume` base (source = image URL, format qcow2) and per-VM volumes using `base_volume_id` with size from `disk_gb`.
6. `cloud-init`: `config/cloud_init.yml.tftpl` (user, ssh key, `package_update`, install `qemu-guest-agent`, `python3`, set hostname) and `config/network_config.yml.tftpl` (static IP, gateway = first host IP of network, DNS 1.1.1.1/8.8.8.8). Render with `templatefile()`; one `libvirt_cloudinit_disk` per VM.
7. `domains.tf`: `libvirt_domain` per VM via `for_each`, attached to `jobboard-net`, serial console, `qemu_agent = true`.
8. `outputs.tf`: `vm_ips` (map), and `ansible_inventory` rendered from `config/inventory.ini.tftpl` into the output (and a `local_file` writing `../ansible/inventory/hosts.ini`).
9. `terraform.tfvars.example`, `.terraform.lock.hcl` committed, and `infra/opentofu/README.md` (prereqs, usage, how to fix libvirt permission issues).
10. Wire the Makefile targets `tofu-plan`, `tofu-apply`, `tofu-destroy`, `inventory`.

## Acceptance criteria
- [ ] `tofu fmt -check`, `tofu validate` pass.
- [ ] `tofu plan` shows network + 2 volumes + 2 cloudinit disks + 2 domains + base volume, no errors.
- [ ] After `tofu apply`: `virsh list --all` shows both VMs running; `ssh ubuntu@10.10.10.10` and `ssh ubuntu@10.10.10.11` work using the key.
- [ ] Inventory file generated with groups `edge` and `data`.
- [ ] A second `tofu plan` shows no changes.

## Verification
```
cd infra/opentofu && tofu init && tofu fmt -check -recursive && tofu validate && tofu plan
tofu apply   # only after showing me the plan summary
virsh list --all
virsh net-list --all
ssh -o StrictHostKeyChecking=accept-new ubuntu@10.10.10.10 hostname
ssh -o StrictHostKeyChecking=accept-new ubuntu@10.10.10.11 hostname
tofu plan -detailed-exitcode   # expect exit 0
```

## Definition of done
Update STATUS.md, commit `feat(infra): provision libvirt network and VMs with OpenTofu`.
