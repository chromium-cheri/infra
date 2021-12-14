create {
  # We are currently building this package only for mac platform.
  platform_re: "mac-.*"
}

create {
  source {
    git {
      repo: "https://github.com/apple/swift-format.git"
      tag_pattern: "0.%s00.0"
    }
  }

  build { tool: "tools/go" }
}

upload { pkg_prefix: "tools" }
