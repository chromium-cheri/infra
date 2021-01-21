create {
  platform_re: "linux-.*"
  source {
    url {
      download_url: "https://github.com/plougher/squashfs-tools/archive/4.4.zip"
      version: "4.4"
    }
    unpack_archive: true
  }
  build {
    no_docker_env: true
  }
}

upload { pkg_prefix: "tools" }
