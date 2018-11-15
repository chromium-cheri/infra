create {
  source {
    git {
      repo: "https://skia.googlesource.com/buildbot"
      version: "git_revision"
    }
    subdir: "go.skia.org/infra"
  }
  build { tool: "go" }
}
upload { pkg_prefix: "skia/tools " }