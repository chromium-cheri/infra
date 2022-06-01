create {
  platform_re: "linux-amd64"
  source {
    url {
      download_url: "https://download.qemu.org/qemu-7.0.0-rc0.tar.xz"
      version: "7.0.0-rc0"
    }
    unpack_archive: true
  }
  build {
    dep: "static_libs/pixman"
  }
}

upload {pkg_prefix: "tools"}
