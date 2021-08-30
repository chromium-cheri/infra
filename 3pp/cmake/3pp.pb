create {
  platform_re: ".*-386"
  unsupported: true
  source {
    cpe_base_address: "cpe:/a:cmake_project:cmake"
  }
}
create {
  platform_re: "linux-.*|mac-.*"
  source {
    git {
      repo: "https://chromium.googlesource.com/external/github.com/Kitware/CMake"
      tag_pattern: "v%s"
      version_restriction {
        op: LT
        val: "3.14rc0"
      }
    }
    cpe_base_address: "cpe:/a:cmake_project:cmake"
  }
  build {
    tool: "build_support/cmake_bootstrap"
    tool: "tools/ninja"
  }
}
upload {
  pkg_prefix: "tools"
}
