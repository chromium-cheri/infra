create {
  platform_re: "linux-.*"
  source {
    url {
      download_url: "https://github.com/plougher/squashfs-tools/archive/4.4.zip"
      version: "4.4"
    }
  }
  build {}
}

upload { pkg_prefix: "tools" }
