create {
  platform_re: "linux-.*"
  source {
    url {
      download_url: "https://zlib.net/zlib-1.2.11.tar.gz"
      version: "1.2.11"
    }
    unpack_archive: true
  }
  build {
    install: "install.sh"
  }
}

create {
  platform_re: "mac-.*"
  source {
    url {
      download_url: "https://zlib.net/zlib-1.2.11.tar.gz"
      version: "1.2.11"
    }
    unpack_archive: true
  }
  build {
    install: "install_mac.sh"
  }
}

upload { pkg_prefix: "static_libs" }
