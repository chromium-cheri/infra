create {
  platform_re: "linux-.*|mac-.*"
  source {
    git {
      repo: "https://git.savannah.gnu.org/git/tar.git"
      tag_pattern: "v%s"
    }
  }
}

upload { pkg_prefix: "tools" }