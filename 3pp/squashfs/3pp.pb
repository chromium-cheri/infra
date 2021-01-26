create {
  platform_re: "linux-.*"
  source {
    url {
      download_url: "https://github.com/plougher/squashfs-tools/archive/4.4.zip"
      version: "4.4"
      extension: "zip"
    }
    unpack_archive: true
    cpe_base_address: "cpe:/a:phillip_lougher:squashfs:4.4"
  }
  build {
    no_docker_env: true
  }
}

upload { pkg_prefix: "tools" }
