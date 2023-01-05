create {
  platform_re: "linux-.*"
   source {
    git {
      repo: "https://github.com/WayneD/rsync"
      tag_pattern: "v%s"
    }
  }
  build {
    # Can also leave as blank since the script name defaults to "install.sh"
    install: "install.sh"
  }
}

upload { pkg_prefix: "tools" }
