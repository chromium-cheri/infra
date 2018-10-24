create {
  platform_re: "linux-.*|mac-.*"
  source {
    cipd {
      pkg: "infra/third_party/source/openssl"
      default_version: "1.1.1"
    }
    unpack_archive: true
  }
  build {}
}

upload { pkg_prefix: "static_libs" }
