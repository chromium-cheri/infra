create {
  platform_re: "linux-.*|mac-.*"
  source { cipd {
    pkg: "infra/third_party/source/ncurses"
    version: "version:6.0"
  }}
}

upload { cipd { pkg_prefix: "infra/third_party/static_libs" }}
