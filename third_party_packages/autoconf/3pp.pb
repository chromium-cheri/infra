create {
  platform_re: "linux-.*|mac-.*"
  source { cipd {
    pkg: "infra/third_party/source/autoconf"
    version: "version:2.69"
  }}
}

upload { cipd { pkg_prefix: "infra/third_party/static_libs" }}
