create {
  platform_re: "linux-.*|mac-.*"
  source {
    url {
      download_url: "https://github.com/libexpat/libexpat/releases/download/R_1_95_8/expat-1.95.8.tar.gz"
      version: "1.95.8"
    }
    unpack_archive: true
    patch_version: "chromium.1"
  }

  build {}
}

upload { pkg_prefix: "static_libs" }
