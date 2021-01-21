create {
  platform_re: "linux-.*"
  source {
    cipd {
      pkg: "infra/third_party/source/squashfs-tools"
      default_version: "4.4"
      original_download_url: "https://github.com/plougher/squashfs-tools"
    }
    unpack_archive: true
  }
  build {
    no_docker_env: true
  }
}

upload { pkg_prefix: "tools" }
