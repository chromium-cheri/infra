create {
  source {
    git {
      repo: "https://chromium.googlesource.com/external/github.com/bazelbuild/buildtools"
      tag_pattern: "%s"
    }
  }

  build { tool: "tools/go" }
}

upload { pkg_prefix: "tools" }
