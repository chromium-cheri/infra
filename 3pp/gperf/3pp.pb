create {
  platform_re: "linux-amd64"
   source {
    git {
      repo: "https://github.com/rurban/gperf"
      tag_pattern: "v%s"
    }
  }
  build {
    dep: "tools/texinfo"
    install: "install.sh"
  }
}

upload { pkg_prefix: "tools" }

