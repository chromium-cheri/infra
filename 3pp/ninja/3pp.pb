create {
  platform_re: ".*-386"
  unsupported: true
}

create {
  source { git {
    repo: "https://chromium.googlesource.com/external/github.com/ninja-build/ninja"
    tag_pattern: "v%s"
  }}
  build {
    tool: "tools/ninja"
  }
}

create {
  platform_re: "mac-.*|linux-.*"
  build {
    tool: "tools/re2c"
  }
}

create {
  platform_re: "windows-.*"
}

upload { pkg_prefix: "tools" }
