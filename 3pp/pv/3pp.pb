create {
  platform_re: "linux-.*"
  source {
    url {
      download_url: "https://www.ivarch.com/programs/sources/pv-1.8.5.tar.gz"
      version: "1.8.5"
    }
    unpack_archive: true
  }
  build {}
}

upload { pkg_prefix: "tools" }
