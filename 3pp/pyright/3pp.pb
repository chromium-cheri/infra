create {
  platform_re: "linux-armv6l|linux-mips.*|linux-riscv.*"
  unsupported: true
}

create {
  # mac, windows, linux 64bit, linux arm 32/64
  platform_re: ".*amd64|.*arm.*"
  source {
    url {
      download_url: "https://github.com/microsoft/pyright/archive/refs/tags/1.1.403.tar.gz"
      version: "1.1.403"
    }
    unpack_archive: true
    # Double check this, Reviewer. I don't know if it's right.
    cpe_base_address: "cpe:/a:pyright:pyright"
  }
  package {
    disable_latest_ref: true
  }
}

create {
  build {
    tool: "tools/nodejs20"
  }
}

create {
  platform_re: "windows-.*"
  build { install: "install_win.sh" }
}

upload {
  pkg_prefix: "tools"
  pkg_name_override: "pyright"
}

