create {
  platform_re: "linux-.*|mac-.*"
  source { cipd {
    pkg: "infra/third_party/source/libidn2"
    version: "version:2.0.4"
  }}
}

upload { cipd { pkg_prefix: "infra/third_party/static_libs" }}
