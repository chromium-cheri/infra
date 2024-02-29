create {
  # Only used on linux
  platform_re: "linux-.*"
  source {
    url {
      download_url: "https://github.com/thkukuk/libnsl/releases/download/v2.0.0/libnsl-2.0.0.tar.xz"
      version: "2.0.0"
    }
    unpack_archive: true
    patch_version: "chromium.2"
  }
  build {
    tool: "tools/sed"
  }
}

upload { pkg_prefix: "static_libs" }
