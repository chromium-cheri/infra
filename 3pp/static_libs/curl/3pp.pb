create {
  platform_re: "linux-.*|mac-.*"

  source {
    url {
      download_url: "https://curl.se/download/curl-7.59.0.tar.gz"
      version: "7.59.0"
    }
    patch_version: "chromium.3"
    unpack_archive: true
  }

  build {
    dep: "static_libs/zlib"
    dep: "tools/libidn2"
  }
}

create {
  platform_re: "linux-.*"

  build {
    dep: "static_libs/zlib"
    dep: "static_libs/openssl"
    dep: "tools/libidn2"
  }
}

upload { pkg_prefix: "static_libs" }
