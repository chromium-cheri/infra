create {
  # We are currently building this package only for linux platform.
  platform_re: "linux-.*"

  source {
    # Upstream doesn't understand how releases work -- they don't create any
    # tags or GH releases, so we have to manually track specific git commits.
    # Fortunately, it doesn't seem to change that often.
    #git {
    #  repo: "https://github.com/protocolbuffers/txtpbfmt"
    #}
    url {
      download_url: "https://github.com/protocolbuffers/txtpbfmt/archive/9485b87fd499cd59e83aef1f4ac4a9ba1aa3a174.tar.gz"
      version: "9485b87fd499cd59e83aef1f4ac4a9ba1aa3a174"
    }
    unpack_archive: true
  }

  build { tool: "tools/go" }
}

upload { pkg_prefix: "tools" }
