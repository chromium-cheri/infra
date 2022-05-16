create {
  platform_re: ".*-386"
  unsupported: true
}

create {
  source { git {
    repo: "https://chromium.googlesource.com/external/github.com/ninja-build/ninja"
    tag_pattern: "v%s"
  }}
}

create {
  platform_re: "mac-.*|linux-.*"
  build {
    tool: "tools/re2c"
  }
}

create {
  build {
    install: "install_bootstrap.sh"
  }
}

upload { pkg_prefix: "tools" }
