create {
  platform_re: ".*-386"
  unsupported: true
}

create {
  source {
    git {
      repo: "https://chromium.googlesource.com/external/github.com/Kitware/CMake"
      tag_pattern: "v%s"
    }
    patch_dir: "patches"
  }

  build {}
}

upload { pkg_prefix: "infra" }
