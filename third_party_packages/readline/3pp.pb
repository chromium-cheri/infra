create {
  platform_re: "linux-.*|mac-.*"
  source { cipd {
    pkg: "infra/third_party/source/readline"
    version: "version:7.0"
  }}
}

upload { pkg_prefix: "infra/third_party/static_libs" }
