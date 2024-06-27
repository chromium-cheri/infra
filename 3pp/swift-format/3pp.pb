create {
  platform_re: "mac-.*"
  source {
    git {
      repo: "https://github.com/swiftlang/swift-format"
      tag_pattern: "%s"
      tag_filter_re: "510.1.0"
    }
    cpe_base_address: "cpe:/a:swiftformat_project:swiftformat"
    patch_version: "chromium.2"
  }
  build {
    tool: "tools/sed"
  }
}

upload { pkg_prefix: "tools" }

