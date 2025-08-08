create {
  platform_re: "linux-amd64"
  source {
    url {
      download_url: "https://download.qemu.org/qemu-9.0.4.tar.xz"
      version: "9.0.0"
    }
    unpack_archive: true
    cpe_base_address: "cpe:/a:qemu:qemu"
    patch_version: "chromium.1"
  }
  build {
    tool: "tools/sed"
    tool: "build_support/ca-bundle"

    dep: "pixman"
    dep: "static_libs/attr"
    dep: "static_libs/libcap-ng"
  }
}

upload { pkg_prefix: "tools" }
