create {
  platform_re: "linux-arm64"
  source {
    git {
      repo: "https://github.com/rr-debugger/rr.git"
      tag_pattern: "%s"
    }
    cpe_base_address: "cpe:/a:rr_project:rr"
  }

  build {
    tool: "tools/cmake"
  }
}

upload { pkg_prefix: "tools" }