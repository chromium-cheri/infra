create {
  platform_re: "linux-.*"
  source {
    git {
      repo: "https://github.com/plougher/squashfs-tools"
      tag_pattern: "4.4",
    }
    patch_dir: "patches"
  }
    unpack_archive: true
  }
  build {
    no_docker_env: true
  }
}

upload { pkg_prefix: "tools" }
