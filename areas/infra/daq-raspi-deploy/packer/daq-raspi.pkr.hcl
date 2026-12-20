packer {
  required_plugins {
    arm = {
      source = "github.com/mkaczanowski/arm"
      # packer/Dockerfile installs release v1.1.7, whose binary reports 1.1.0.
      version = ">= 1.1.0"
    }
  }
}

variable "raspios_url" {
  type        = string
  description = "Raspberry Pi OS Lite image (.img.xz) to start from."
}

variable "raspios_checksum" {
  type        = string
  description = "SHA-256 of the file at raspios_url."
}

variable "image_path" {
  type        = string
  default     = "daq-raspi.img"
  description = "Where to write the built image."
}

locals {
  # A fixed mount point, so that Ansible on the host can reach the image's root.
  rootfs     = "/tmp/daq-raspi-rootfs"
  deploy_dir = abspath("${path.root}/..")
}

source "arm" "raspios" {
  file_urls             = [var.raspios_url]
  file_checksum         = var.raspios_checksum
  file_checksum_type    = "sha256"
  file_target_extension = "xz"
  file_unarchive_cmd    = ["xz", "--decompress", "$ARCHIVE_PATH"]

  # Grow the image so that the packages and Docker fit; the root partition
  # takes the new space. Raspberry Pi OS grows it again to fill the SD card.
  image_build_method = "resize"
  image_path         = var.image_path
  image_size         = "4GiB"
  image_type         = "dos"
  image_mount_path   = local.rootfs

  # Must match the partition table of the image at raspios_url (fdisk -l).
  image_partitions {
    name         = "boot"
    type         = "c"
    start_sector = 16384
    filesystem   = "vfat"
    size         = "512M"
    mountpoint   = "/boot/firmware"
  }

  image_partitions {
    name         = "root"
    type         = "83"
    start_sector = 1064960
    filesystem   = "ext4"
    size         = "0" # all remaining space
    mountpoint   = "/"
  }

  image_chroot_env             = ["PATH=/usr/local/bin:/usr/local/sbin:/usr/bin:/usr/sbin:/bin:/sbin"]
  qemu_binary_source_path      = "/usr/bin/qemu-aarch64-static"
  qemu_binary_destination_path = "/usr/bin/qemu-aarch64-static"
}

build {
  sources = ["source.arm.raspios"]

  # Ansible runs here and enters the image through its chroot connection, so
  # the image does not need Ansible. The chroot has no DNS of its own, so the
  # host's resolver is lent to it for the run.
  provisioner "shell-local" {
    inline = [
      "mv '${local.rootfs}/etc/resolv.conf' '${local.rootfs}/etc/resolv.conf.image'",
      "cp --dereference /etc/resolv.conf '${local.rootfs}/etc/resolv.conf'",
      "cd '${local.deploy_dir}'",
      "ansible-playbook --connection=community.general.chroot --inventory='${local.rootfs},' --extra-vars=image_build=true build.yml",
      "mv '${local.rootfs}/etc/resolv.conf.image' '${local.rootfs}/etc/resolv.conf'",
      # cloud-init applies these on first boot: hostname, SSH, and Wi-Fi unblock.
      "cp cloud-init/user-data cloud-init/meta-data cloud-init/network-config '${local.rootfs}/boot/firmware/'",
    ]
  }
}
