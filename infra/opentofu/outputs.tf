locals {
  ansible_inventory = templatefile("${path.module}/config/inventory.ini.tftpl", {
    vms        = var.vms
    admin_user = var.admin_user
  })
}

resource "local_file" "ansible_inventory" {
  content         = local.ansible_inventory
  filename        = "${path.module}/../ansible/inventory/hosts.ini"
  file_permission = "0644"
}

output "vm_ips" {
  description = "Map of VM role to static IP address"
  value       = { for k, v in var.vms : k => v.ip }
}

output "ansible_inventory" {
  description = "Rendered Ansible inventory"
  value       = local.ansible_inventory
}
