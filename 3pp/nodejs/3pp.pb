create {
  platform_re: "linux-armv6l|linux-mips.*"
  unsupported: true
  source {
    cpe_base_address: "cpe:/a:nodejs:nodejs"
  }
}
create {
  platform_re: ".*amd64|.*arm.*"
  source {
    script {
      name: "fetch.py"
    }
    unpack_archive: true
    cpe_base_address: "cpe:/a:nodejs:nodejs"
  }
}
upload {
  pkg_prefix: "tools"
}
