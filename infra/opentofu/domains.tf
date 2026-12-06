resource "libvirt_domain" "vm" {
  for_each = var.vms

  name       = each.value.name
  memory     = each.value.memory
  vcpu       = each.value.vcpu
  qemu_agent = true
  autostart  = true

  cloudinit = libvirt_cloudinit_disk.vm_init[each.key].id

  network_interface {
    network_id = libvirt_network.jobboard_net.id
  }

  disk {
    volume_id = libvirt_volume.vm_disk[each.key].id
  }

  console {
    type        = "pty"
    target_port = "0"
    target_type = "serial"
  }

  console {
    type        = "pty"
    target_type = "virtio"
    target_port = "1"
  }

  graphics {
    type        = "spice"
    listen_type = "address"
    autoport    = true
  }
}
