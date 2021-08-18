create {
  source {
    script {
      name: "source.sh"
    }
  }

  build { tool: "tools/go" }
}

upload { pkg_prefix: "go/github.com/grpc" }
