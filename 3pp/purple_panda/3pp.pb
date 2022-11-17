create {
  platform_re: "mac-arm64"
  source {
    git {
      repo: "https://chrome-internal.googlesource.com/infra/infra_internal.git"
      tag_pattern: "HEAD"
    }
  }

  build {
  	install: "install.sh"
  }
}

upload { pkg_prefix: "tools" }