create {
  platform_re: "linux-.*|mac-.*"
  source { cipd {
    pkg: "infra/third_party/source/zlib"
    version: "version:1.2.11"
  }}
}

upload { cipd { pkg_prefix: "infra/third_party/static_libs" }}
