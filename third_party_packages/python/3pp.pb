create {
  source { patch_version: "chromium.14" }
  verify { test: "python_test.py" }
}

create {
  platform_re: "mac-.*"
  build {
    tool: "autoconf"
    tool: "sed"
  }
}

create {
  platform_re: "linux-.*|mac-.*"
  source { git {
    repo: "https://chromium.googlesource.com/external/github.com/git/git"
    tag_pattern: "v%s",
    patch_dir: "patches"
  }}
}

create {
  platform_re: "mac-.*"
  build {
    dep: "bzip2"
    dep: "readline"
    dep: "ncurses"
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
    dep: "ncurses"
    dep: "zlib"
    dep: "sqlite"
    dep: "openssl"


    # On Linux, we need to explicitly build libnsl; on other platforms, it is
    # part of 'libc'.
    dep: "nsl"
  }
}

upload { pkg_prefix: "infra" }
