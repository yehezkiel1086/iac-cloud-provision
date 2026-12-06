# OpenTofu Infrastructure (`infra/opentofu`)

Provisions an isolated NAT libvirt network (`jobboard-net`, `10.10.10.0/24`, DHCP disabled) and two Ubuntu 22.04 KVM VMs (`jobboard-edge` at `10.10.10.10` and `jobboard-data` at `10.10.10.11`) using cloud-init for static IPs and SSH key injection.

## Prerequisites

- Linux host with KVM enabled (`/dev/kvm`)
- `libvirtd` / `qemu-kvm` running and a `default` storage pool active
- `tofu` (`>= 1.6`)
- `mkisofs` or `genisoimage` (required by the `libvirt` provider to build cloud-init ISOs)
- An SSH key pair (default: `~/.ssh/id_ed25519.pub`)

Run `bash scripts/check-prereqs.sh` from the repository root to verify.

## Usage

```bash
cp infra/opentofu/terraform.tfvars.example infra/opentofu/terraform.tfvars
# Edit terraform.tfvars if your ssh_public_key_path or storage_pool differs

task tofu-plan
task tofu-apply
```

Verify the VMs and SSH access:

```bash
virsh list --all
virsh net-list --all
ssh -o StrictHostKeyChecking=accept-new ubuntu@10.10.10.10 hostname
ssh -o StrictHostKeyChecking=accept-new ubuntu@10.10.10.11 hostname
```

To regenerate the Ansible inventory file (`infra/ansible/inventory/hosts.ini`):

```bash
task inventory
```

To tear down the VMs and network:

```bash
task tofu-destroy
```

## Troubleshooting libvirt permissions

1. **Permission denied on `/var/run/libvirt/libvirt-sock` or `/dev/kvm`:**
   ```bash
   sudo usermod -aG libvirt,kvm "$USER"
   newgrp libvirt
   ```
2. **AppArmor / QEMU permission denied on cloud-init ISO or base image:**
   In `/etc/libvirt/qemu.conf`, ensure `security_driver = "none"` (or configure AppArmor/ownership so `libvirt-qemu` can read the storage pool directory), then restart libvirtd:
   ```bash
   sudo systemctl restart libvirtd
   ```
3. **Default storage pool missing or inactive:**
   ```bash
   virsh pool-list --all
   virsh pool-start default
   virsh pool-autostart default
   ```
