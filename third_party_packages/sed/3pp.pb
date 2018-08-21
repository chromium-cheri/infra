create {
  platform_re: "linux-.*|mac-.*"
  source { cipd {
    pkg: "infra/third_party/source/gnu_sed"
    version: "version:4.2.2"
  }}
}

upload { pkg_prefix: "infra/third_party/tools" }
