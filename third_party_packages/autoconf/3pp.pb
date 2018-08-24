create {
  platform_re: "linux-.*|mac-.*"
  source { cipd {
    pkg: "infra/third_party/source/autoconf"
    default_version: "2.69"
  }}
}

upload { pkg_prefix: "infra/third_party/static_libs" }
