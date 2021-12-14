create {
  # We are currently building this package only for mac platform.
  platform_re: "mac-.*"
}

create {
  source {
    git {
      repo: "https://chromium.googlesource.com/external/github.com/bufbuild/buf"
      tag_pattern: "upstream/0.%s00.0"
    }
  }

  build { tool: "tools/go" }
}

upload { pkg_prefix: "tools" }
