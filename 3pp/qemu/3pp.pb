create {
  platform_re: "linux-.*"
  source {
    url {
      download_url: "https://download.qemu.org/qemu-7.0.0-rc3.tar.xz"
      version: "7.0.0-rc3"
    }
    unpack_archive: true
  }
  build {
    dep: "glib"
    dep: "meson"
    dep: "pixman"
  }
}

upload {pkg_prefix: "tools"}
