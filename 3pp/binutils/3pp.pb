create {
  platform_re: ".*-arm.*|.*-mips.*|.*-riscv.*"
  unsupported: true
  source {
    cpe_base_address: "cpe:/a:gnu:binutils:-"
  }
}

create {
  platform_re: "linux-.*|mac-.*"
  source {
    url {
      download_url: "https://ftp.gnu.org/gnu/binutils/binutils-2.31.tar.gz"
      version: "2.31"
    }
    unpack_archive: true
    patch_version: "chromium.1"
  }
  build {
    tool: "tools/texinfo"
    tool: "tools/sed"
  }
}

create {
  platform_re: "windows-.*"
  source {
    url {
      download_url: "https://ftp.gnu.org/gnu/binutils/binutils-2.31.tar.gz"
      version: "2.31"
    }
    unpack_archive: true
    patch_version: "chromium.1"
  }
  build {
    install: "install_win.sh"
    tool: "build_support/mingw"
  }
}

upload { pkg_prefix: "tools" }
