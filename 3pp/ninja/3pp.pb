create {
  platform_re: ".*-386"
  unsupported: true
  source {
    cpe_base_address: "cpe:/a:ninka_project:ninka"
  }
}
create {
  source {
    git {
      repo: "https://chromium.googlesource.com/external/github.com/ninja-build/ninja"
      tag_pattern: "v%s"
    }
    cpe_base_address: "cpe:/a:ninka_project:ninka"
  }
}
create {
  platform_re: "mac-.*|linux-amd64"
  source {
    cpe_base_address: "cpe:/a:ninka_project:ninka"
  }
  build {
    tool: "tools/re2c"
  }
}
create {
  platform_re: "linux-arm.*|linux-mips.*"
  source {
    cpe_base_address: "cpe:/a:ninka_project:ninka"
  }
  build {
    tool: "tools/ninja"
    tool: "tools/re2c"
  }
}
create {
  platform_re: "windows-.*|mac-.*|linux-amd64"
  source {
    cpe_base_address: "cpe:/a:ninka_project:ninka"
  }
  build {
    install: "install_bootstrap.sh"
  }
}
upload {
  pkg_prefix: "tools"
}
