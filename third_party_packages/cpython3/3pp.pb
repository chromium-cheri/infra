create {
  source { patch_version: "chromium.1" }
  verify { test: "python_test.py" }
}

create {
  platform_re: "linux-.*|mac-.*"
  source {
    git {
      repo: "https://chromium.googlesource.com/external/github.com/python/cpython"
      tag_pattern: "v%s",
    }
    patch_dir: "patches"
  }
  build {
    tool: "autoconf"
    tool: "sed"            # Used by python's makefiles
    tool: "pip_bootstrap"

    tool: "cpython3_bootstrap"
  }
}

create {
  platform_re: "mac-.*"
  build {
    dep: "bzip2"
    dep: "ncursesw"
    dep: "openssl"
    dep: "readline"
    dep: "sqlite"
    dep: "xzutils"
    dep: "zlib"
  }
}

create {
  platform_re: "linux-.*"
  build {
    dep: "bzip2"
    dep: "ncursesw"
    dep: "openssl"
    dep: "readline"
    dep: "sqlite"
    dep: "xzutils"
    dep: "zlib"

    # On Linux, we need to explicitly build libnsl; on other platforms, it is
    # part of 'libc'.
    dep: "nsl"
  }
}

upload { pkg_prefix: "infra/python" }
