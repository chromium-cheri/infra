create {
  source { git {
    repo: "https://chromium.googlesource.com/external/github.com/Kitware/CMake"
    tag_pattern: "v%s"
  }}

  build {
    tool: "cmake@3.11.4"
    tool: "ninja@1.8.2"
  }
}

upload { pkg_prefix: "infra" }
