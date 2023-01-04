create {
  platform_re: "linux-.*"
   source {
    git {
      repo: "https://git.savannah.gnu.org/git/parted.git"
      tag_pattern: "v%s"
    }
  }
  build {
    dep: "tools/rsync"
    dep: "tools/gettext"
    dep: "tools/gperf"
    # Can also leave as blank since the script name defaults to "install.sh"
    install: "install.sh"
  }
}

upload { pkg_prefix: "tools3" }

