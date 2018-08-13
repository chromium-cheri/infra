create {
  platform_re: "linux-.*|mac-.*"
  source { cipd {
    pkg: "infra/third_party/source/pcre2"
    version: "version:10.23"
  }}
}

upload { cipd { pkg_prefix: "infra/third_party/static_libs" }}
