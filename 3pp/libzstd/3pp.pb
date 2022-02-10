create {
  platform_re: "linux-.*"
  source {
    git {
      repo: "https://github.com/facebook/zstd.git"
    }
  }
  build {
  }
}

upload { pkg_prefix: "static_libs4" }

