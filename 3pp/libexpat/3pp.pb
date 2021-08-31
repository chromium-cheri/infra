create {
  platform_re: "linux-.*|mac-.*"
  source {
    git {
      repo: "https://github.com/libexpat/libexpat"
      tag_pattern: "R_%s"
      version_join: "_"
    }
    cpe_base_address: "cpe:/a:libexpat_project:libexpat"
  }
  build {
    tool: "tools/autoconf"
    tool: "tools/automake"
    tool: "tools/libtool"
    tool: "tools/sed"
  }
}
upload {
  pkg_prefix: "static_libs"
}
