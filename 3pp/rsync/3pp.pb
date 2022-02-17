create {
  platform_re: "linux-.*|mac-.*"
  source {
    git {
      repo: "https://git.samba.org/rsync.git"
      tag_pattern: "v%s"
    }
  }
  build {
  }
}

upload { pkg_prefix: "tools" }
