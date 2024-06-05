create {
  platform_re: "windows-.*"
  source {
    url {
      download_url: "https://ftp.gnu.org/gnu/m4/m4-1.4.19.tar.gz"
      version: "1.4.19"
    }
    unpack_archive: true
  }
  build { 
    tool: "tools/binutils"
  }
}

upload { pkg_prefix: "tools" }
