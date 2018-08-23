create {
  platform_re: "linux-.*|mac-.*"
  source { cipd {
    pkg: "infra/third_party/source/sqlite-autoconf"
    default_version: "3.19.3"
  }}
}

upload { pkg_prefix: "infra/third_party/static_libs" }
