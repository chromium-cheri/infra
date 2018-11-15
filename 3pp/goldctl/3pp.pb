create {
  source {
    git {
      repo: "https://skia.googlesource.com/buildbot"
      version: "git_revision"
    }
    subdir: "gold-client/cmd/goldctl"
  }
  build { tool: "go" }
}
upload { pkg_prefix: "skia/tools" }