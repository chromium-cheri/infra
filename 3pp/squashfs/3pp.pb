create {
  platform_re: "linux-.*"
  source {
    git {
      repo: "https://github.com/plougher/squashfs-tools"
      tag_pattern: "4.4",
    }
    cpe_base_address: "cpe:/a:phillip_lougher:squashfs:4.4"
  }
  build {}
}

upload { pkg_prefix: "tools" }
