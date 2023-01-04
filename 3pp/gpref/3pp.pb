create {
  platform_re: "linux-.*"
   source {
    git {
      repo: "https://git.savannah.gnu.org/git/gperf.git"
      tag_pattern: "v%s"
    }
  }
  build {
    install: "install.sh"
  }
}

upload { pkg_prefix: "tools" }

