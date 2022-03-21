create {
  platform_re: "linux-.*|.*-amd64"
  source {
    script { name: "fetch.py" }
    unpack_archive: true
    cpe_base_address: "cpe:/a:openocd:open_on-chip_debugger"
  }

  build {}
}

upload { pkg_prefix: "tools" }
