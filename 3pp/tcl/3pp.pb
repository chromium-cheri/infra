create {
  platform_re: "linux-amd64",
  source {
    git {
      repo: "https://github.com/tcltk/tcl"
      tag_pattern: "core-%s"
    }
  }
  build {
    tool: "tools/autoconf"
  }
}

upload { pkg_prefix: "tools" }

