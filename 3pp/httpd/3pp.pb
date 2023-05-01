create {
  platform_re: "linux-amd64|mac-.*"
  source {
    url {
      download_url: "https://archive.apache.org/dist/httpd/httpd-2.4.38.tar.gz"
      version: "2.4.38"
    }
    unpack_archive: true
    patch_dir: "patches"
    patch_version: "chromium.2"
  }

  build {
    tool: "tools/sed"

    dep: "static_libs/apr"
    dep: "static_libs/apr-util"
    dep: "static_libs/pcre"
    dep: "static_libs/openssl"
  }
}

create {
  platform_re: "windows-arm64"
  source {
    script { name: "fetch_win.py" }
    unpack_archive: false
    patch_version: "chromium.5"
  }
  build {
    tool: "tools/cmake"
    tool: "tools/perl"
    tool: "tools/nasm"
    tool: "build_support/mingw"
    install: "install_win.py"

    dep: "static_libs/openssl"
  }
}


upload { pkg_prefix: "tools" }
