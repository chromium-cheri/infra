create {
  platform_re: "linux-.*|mac-.*"
  source { cipd {
    pkg: "infra/third_party/source/sqlite-autoconf"
    version: "version:3.19.3"
  }}
}

upload { cipd { pkg_prefix: "infra/third_party/static_libs" }}
