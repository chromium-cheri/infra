create {
  platform_re: "linux-.*|mac-.*"

  source { git {
    repo: "https://github.com/westes/flex"
    tag_pattern: "v%s"
  }}

  build {
    tool: "tools/autoconf"
    tool: "tools/gettext"
  }
}

upload { pkg_prefix: "tools" }
