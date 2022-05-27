create {
  platform_re: "linux-.*"
  source {
    url {
      download_url: "https://github.com/mesonbuild/meson/releases/download/0.62.1/meson-0.62.1.tar.gz"
      version: "0.62.1"
    }
    unpack_archive: true
  }
}

upload {pkg_prefix: "static_libs"}
