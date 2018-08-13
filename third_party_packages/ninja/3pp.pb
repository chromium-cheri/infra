create {
  platform_re: "windows-386"
  unsupported: true
}

create {
  source { git {
    repo: "https://chromium.googlesource.com/external/github.com/ninja-build/ninja"
    tag_pattern: "v%s"
  }}
}

upload { cipd { pkg_prefix: "infra" }}
