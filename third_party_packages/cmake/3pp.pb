create {
  source {
    git {
      repo: "https://chromium.googlesource.com/external/github.com/Kitware/CMake"
      tag_pattern: "v%s"
    }
    patch_dir: "patches"
  }

  build {
    tool: "cmake@3.11.4"
    tool: "ninja"
  }
}

# The current cmake@3.11.4 bootstrap binary isn't statically linked, and targets
# a newer libc than dockerbuild uses for intel 32/64-bit architectures.
create {
  platform_re: "linux-amd64|linux-x86"
  build {
    tool: "ninja"
    install: "install_native.sh"
  }
}

upload { pkg_prefix: "infra" }
