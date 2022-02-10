create {
  platform_re: "linux-.*"
  source {
    git {
      repo: "https://github.com/facebook/zstd.git"
      version: "v1.5.2"
    }
  }
  build {
  }
}

upload { pkg_prefix: "static_libs" }

