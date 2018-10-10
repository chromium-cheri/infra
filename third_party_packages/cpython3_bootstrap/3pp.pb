create {
  platform_re: "linux-.*|mac-.*"
  source {
    git {
      repo: "https://chromium.googlesource.com/external/github.com/python/cpython"
      tag_pattern: "v%s",
    }
  }
  build {
    tool: "autoconf"
    tool: "sed"            # Used by python's makefiles
    tool: "pip_bootstrap"
  }
}

create {
  platform_re: "mac-.*"
  build {
    dep: "bzip2"
    dep: "readline"
    dep: "ncursesw"
    dep: "zlib"
    dep: "sqlite"
    dep: "openssl"
  }
}

create {
  platform_re: "linux-.*"
  build {
    dep: "bzip2"
    dep: "readline"
    dep: "ncursesw"
    dep: "zlib"
    dep: "sqlite"
    dep: "openssl"

    # On Linux, we need to explicitly build libnsl; on other platforms, it is
    # part of 'libc'.
    dep: "nsl"
  }
}

upload { pkg_prefix: "infra/third_party/tools" }
