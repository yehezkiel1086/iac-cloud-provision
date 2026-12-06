resource "libvirt_volume" "ubuntu_base" {
  name   = "jobboard-ubuntu-22.04-base.qcow2"
  pool   = var.storage_pool
  source = var.ubuntu_image_url
  format = "qcow2"
}

resource "libvirt_volume" "vm_disk" {
  for_each = var.vms

  name           = "${each.value.name}.qcow2"
  pool           = var.storage_pool
  base_volume_id = libvirt_volume.ubuntu_base.id
  size           = each.value.disk_gb * 1024 * 1024 * 1024
  format         = "qcow2"
}
