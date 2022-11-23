create {
  platform_re: "linux-.*|mac-.*"
  source {
    url {
      download_url: "https://github.com/libffi/libffi/archive/v3.2.1.tar.gz"
      version: "3.2.1"
    }
    patch_version: "chromium.3"
    unpack_archive: true
    cpe_base_address: "cpe:/a:libffi_project:libffi"
  }
  build {
    tool: "tools/autoconf"
    tool: "tools/automake"
    tool: "tools/libtool"
    tool: "tools/texinfo"
    tool: "tools/sed"
  }
}

create {
  platform_re: "mac-.*"
  source {
    patch_dir: "mac_patches"
  }
  build {
    tool: "tools/autoconf"
    tool: "tools/automake"
    # Pin cpython38 to avoid a circular dependency.
    tool: "tools/cpython38@3.8.10"
    tool: "tools/libtool"
    tool: "tools/texinfo"
    tool: "tools/sed"
  }
}

upload { pkg_prefix: "static_libs" }
