create {
  platform_re: "linux-.*"
  source {
    url {
      download_url: "https://github.com/plougher/squashfs-tools/archive/refs/tags/4.5.zip"
      version: "4.5"
    }
    unpack_archive: true
    cpe_base_address: "cpe:/a:phillip_lougher:squashfs:4.4"
    patch_dir: "patches"
    patch_version: "chromium.1"
  }
  build {
    dep: "static_libs/libzstd"
    tool: "tools/sed"
    no_docker_env: true
  }
}

upload { pkg_prefix: "tools" }
