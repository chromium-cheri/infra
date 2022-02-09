create {
  platform_re: "linux-.*|mac-.*"
  source {
    url {
      download_url: "https://mirrors.kernel.org/gnu/ed/ed-1.18.tar.lz"
      version: "1.18"
    }
    unpack_archive: true
  }
  build {
    tool: "tools/texinfo"
  }
}

upload { pkg_prefix: "tools" }
