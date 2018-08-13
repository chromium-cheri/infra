create {
  platform_re: "linux-.*|mac-.*"

  source { cipd {
    pkg: "infra/third_party/source/curl"
    version: "version:7.59.0"
  }}

  dep: "zlib"
  dep: "libidn2"
}

create {
  platform_re: "linux-.*"

  dep: "zlib"
  dep: "libidn2"
  dep: "openssl"
}

upload { cipd { pkg_prefix: "infra/third_party/static_libs" }}
