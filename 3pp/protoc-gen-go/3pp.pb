create {
  # We are currently building this package only for linux platform.
  platform_re: "linux-.*"
  unsupported: true
}

create {
  source {
    git {
      repo: "https://chromium.googlesource.com/external/github.com/golang/protobuf"
      tag_pattern: "v%s"
    }

    subdir: "src/github.com/golang/protobuf"
  }

  build { tool: "tools/go" }
}

upload { pkg_prefix: "go/github.com/golang" }
