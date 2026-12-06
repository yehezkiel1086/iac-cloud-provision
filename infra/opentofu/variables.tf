variable "libvirt_uri" {
  description = "Libvirt connection URI"
  type        = string
  default     = "qemu:///system"
}

variable "storage_pool" {
  description = "Libvirt storage pool name for VM disks and cloud-init ISOs"
  type        = string
  default     = "default"
}

variable "ubuntu_image_url" {
  description = "URL or local file path to the Ubuntu 22.04 (jammy) cloud image"
  type        = string
  default     = "https://cloud-images.ubuntu.com/jammy/current/jammy-server-cloudimg-amd64.img"
}

variable "ssh_public_key_path" {
  description = "Path to the SSH public key injected into cloud-init for admin_user"
  type        = string
  default     = "~/.ssh/id_ed25519.pub"
}

variable "admin_user" {
  description = "Default SSH user created by cloud-init"
  type        = string
  default     = "ubuntu"
}

variable "network_cidr" {
  description = "CIDR block for the isolated NAT libvirt network"
  type        = string
  default     = "10.10.10.0/24"
}

variable "vms" {
  description = "Map of VM definitions keyed by Ansible group role (edge, data)"
  type = map(object({
    name    = string
    ip      = string
    vcpu    = number
    memory  = number
    disk_gb = number
  }))
  default = {
    edge = {
      name    = "jobboard-edge"
      ip      = "10.10.10.10"
      vcpu    = 2
      memory  = 2048
      disk_gb = 15
    }
    data = {
      name    = "jobboard-data"
      ip      = "10.10.10.11"
      vcpu    = 2
      memory  = 4096
      disk_gb = 30
    }
  }
}
