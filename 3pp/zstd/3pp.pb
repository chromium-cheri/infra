create {
  platform_re: "linux-.*"
  source {
    url {
      download_url: "https://github.com/facebook/zstd/releases/download/v1.5.2/zstd-1.5.2.tar.gz"
      version: "1.5.2"
    }
    unpack_archive: true
  }
  build {}
}

upload { pkg_prefix: "static_libs" }
