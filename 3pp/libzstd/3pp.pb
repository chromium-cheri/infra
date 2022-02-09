create {
  platform_re: "linux-.*"
  source {
    git {
      repo: "https://github.com/facebook/zstd.git"
    }
  }
  build {
    no_docker_env: true
  }
}

upload { pkg_prefix: "static_libs" }

