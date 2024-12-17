create {
  platform_re: "linux-amd64"
  source {
    git {
      repo: "https://chromium.googlesource.com/external/github.com/Pernosco/on-prem"
    }
  }
}

upload { pkg_prefix: "tools" }