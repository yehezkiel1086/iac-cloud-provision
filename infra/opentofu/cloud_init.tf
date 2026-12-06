locals {
  network_prefix  = split("/", var.network_cidr)[1]
  network_gateway = cidrhost(var.network_cidr, 1)
  ssh_public_key  = trimspace(file(pathexpand(var.ssh_public_key_path)))
}

resource "libvirt_cloudinit_disk" "vm_init" {
  for_each = var.vms

  name = "${each.value.name}-cloudinit.iso"
  pool = var.storage_pool

  user_data = templatefile("${path.module}/config/cloud_init.yml.tftpl", {
    hostname       = each.value.name
    admin_user     = var.admin_user
    ssh_public_key = local.ssh_public_key
  })

  network_config = templatefile("${path.module}/config/network_config.yml.tftpl", {
    ip      = each.value.ip
    prefix  = local.network_prefix
    gateway = local.network_gateway
  })
}
