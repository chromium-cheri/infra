create {
  platform_re: "mac-arm64"
  source {
    git {
      repo: "https://source.corp.google.com/chromium_infra_internal/infra_internal/tools/purple_panda/"
      tag_pattern: "HEAD"
    }
  }

  build {
  	install: "install.sh"
  }
}

upload { pkg_prefix: "tools" }