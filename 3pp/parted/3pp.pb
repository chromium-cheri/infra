create {
  platform_re: "linux-amd64"
   source {
    git {
      repo: "https://git.savannah.gnu.org/git/parted.git"
      tag_pattern: "v%s"
    }
    patch_version: "test"
  }
  build {
    dep: "tools/rsync"
    dep: "tools/gettext"
    dep: "tools/gperf"
    dep: "static_libs/libuuid"
    # Can also leave as blank since the script name defaults to "install.sh"
    install: "install.sh"
  }
}

upload { pkg_prefix: "tools3" }

