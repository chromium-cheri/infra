create {
  platform_re: "linux-.*|mac-.*"

  source { cipd {
    pkg: "infra/third_party/source/bzip2"
    version: "version:1.0.6"
  }}
}

upload { cipd { pkg_prefix: "infra/third_party/static_libs" }}
