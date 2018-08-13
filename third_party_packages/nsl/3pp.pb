create {
  platform_re: "linux-.*|mac-.*"
  source { cipd {
    pkg: "infra/third_party/source/nsl"
    version: "version:1.0.4"
  }}
}

upload { cipd { pkg_prefix: "infra/third_party/static_libs" }}
