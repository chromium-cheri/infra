create {
  source {
    git {
      repo: "https://github.com/openocd-org/openocd"
    }
  }

  build {
    tool: "tools/autoconf"
    tool: "tools/automake"
    tool: "tools/libtool"
    tool: "tools/texinfo"

    dep: "static_libs/curl"
  }
}

upload { pkg_prefix: "tools" }
