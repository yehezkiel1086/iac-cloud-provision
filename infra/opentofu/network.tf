resource "libvirt_network" "jobboard_net" {
  name      = "jobboard-net"
  mode      = "nat"
  addresses = [var.network_cidr]
  autostart = true

  dhcp {
    enabled = false
  }
}
