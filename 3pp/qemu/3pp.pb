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
    dep: "static_libs/glib"
    dep: "static_libs/meson"
    dep: "static_libs/pixman"
    dep: "static_libs/glibc"
  }
}

upload {pkg_prefix: "tools"}
