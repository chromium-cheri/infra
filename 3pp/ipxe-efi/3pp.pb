create {
  platform_re: "linux-amd64"
  source {
    git {
      repo: "https://github.com/ipxe/ipxe.git"
      tag_pattern: "v%s"
    }
  }
  build {
    tool: "infra/3pp/tools/sed/linux-amd64"
  }
}

upload { pkg_prefix: "tools" }
