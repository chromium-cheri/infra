create {
  platform_re: "linux-.*|mac-.*",
  source { cipd {
    pkg: "infra/third_party/source/pcre"
    version: "version:8.41"
  }}
}

upload { pkg_prefix: "infra/third_party/static_libs" }
