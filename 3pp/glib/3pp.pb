create {
  platform_re: "linux-.*"
  source {
    url {
      download_url: "https://download.gnome.org/sources/glib/2.72/glib-2.72.1.tar.xz"
      version: "2.72.1"
    }
    unpack_archive: true
  }
  build {
    dep: "meson"
  }
}

upload {pkg_prefix: "static_libs"}
