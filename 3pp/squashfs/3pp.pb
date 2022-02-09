create {
  platform_re: "linux-.*"
  source {
    url {
      download_url: "https://github.com/plougher/squashfs-tools/archive/4.5.tar.gz"
      version: "4.5"
    }
    unpack_archive: true
  }
  build {
    dep: "static_libs/libzstd"
    tool: "tools/sed"
    no_docker_env: true
  }
}

upload { pkg_prefix: "tools" }
