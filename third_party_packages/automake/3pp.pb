create {
  platform_re: "linux-.*|mac-.*"

  source { cipd {
    pkg: "infra/third_party/source/automake"
    version: "version:1.15"
  }}

  tools: "autoconf"
}

upload { cipd { pkg_prefix: "infra/third_party/tools" }}
