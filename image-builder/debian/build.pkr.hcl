packer {
  required_plugins {
    name = {
      version = "~> 1"
      source  = "github.com/hashicorp/proxmox"
    }
  }
}

variable "username" {
  type = string
}
variable "password" {
  type = string
}
variable "hostname" {
  type = string
}
variable "domain" {
  type = string
}
variable "iso_storage_pool" {
  type = string
}
variable "bridge" {
  type = string
}
variable "storage_pool" {
  type = string
}
variable "template_name" {
  type = string
}
variable "template_description" {
  type = string
}
variable "locale" {
  type = string
}
variable "language" {
  type = string
}
variable "keymap" {
  type = string
}
variable "country" {
  type = string
}

source "proxmox-iso" "debian-12" {
  # Serve the `http` directory via HTTP, used for preseeding the Debian installer.
  http_directory = "http"
  http_port_min  = 9990
  http_port_max  = 9999
  insecure_skip_tls_verify = true

  # This user is configured in the preseed file.
  ssh_username     = "${var.username}"
  ssh_password     = "${var.password}"
  ssh_wait_timeout = "1000s"

  boot_key_interval = "30ms"
  boot_command = [
    "<down><tab>", # non-graphical install
    "preseed/url=http://{{ .HTTPIP }}:{{ .HTTPPort }}/preseed.cfg ",
    "language=${var.language} locale=${var.locale} ",
    "country=${var.country} keymap=${var.keymap} ",
    "hostname=${var.hostname} domain=${var.domain} ",
    "<enter><wait>",
  ]
  boot_wait = "10s"

  memory = 1024
  disks {
    disk_size    = "5G"
    storage_pool = "{{ var.storage_pool }}"
    type         = "scsi"
  }
  efi_config {
    efi_storage_pool  = "{{ var.storage_pool }}"
    efi_type          = "4m"
    pre_enrolled_keys = true
  }

  boot_iso {
    type             = "scsi"
    iso_url          = "https://cdimage.debian.org/cdimage/release/12.11.0/amd64/iso-cd/debian-12.11.0-amd64-netinst.iso"
    iso_storage_pool = "{{ var.iso_storage_pool }}"
    unmount          = true
    iso_checksum     = "sha512:0921d8b297c63ac458d8a06f87cd4c353f751eb5fe30fd0d839ca09c0833d1d9934b02ee14bbd0c0ec4f8917dde793957801ae1af3c8122cdf28dde8f3c3e0da"
  }

  network_adapters {
    bridge = "{{ var.bridge }}"
    model  = "virtio"
  }

  node                 = "{{ var.proxmox_node }}"
  username             = "{{ var.proxmox_username }}"
  password             = "{{ var.proxmox_password }}"
  proxmox_url          = "{{ var.proxmox_url }}"
  ssh_timeout          = "15m"
  template_description = "{{ var.template_description }}"
  template_name        = "{{ var.template_name }}"
}

build {
  sources = ["source.proxmox-iso.debian-12"]

  provisioner "file" {
    destination = "/tmp/configure-qemu-image.sh"
    source      = "configure-qemu-image.sh"
  }

  provisioner "shell" {
    inline = [
      "sh -cx 'sudo bash /tmp/configure-qemu-image.sh'"
    ]
  }

  post-processor "manifest" {
    keep_input_artifact = true
  }
}
