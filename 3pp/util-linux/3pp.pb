create {
  platform_re: "linux-amd64"
   source {
    git {
      repo: "https://github.com/util-linux/util-linux"
      tag_pattern: "v%s"
    }
  }
  build {
    dep: "tools/gettext"
    install: "install.sh"
  }
}

upload { pkg_prefix: "static-libs" }
