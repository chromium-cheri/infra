create {
  platform_re: "windows-amd64"
  source {
    url {
      download_url: "https://github.com/brechtsanders/winlibs_mingw/releases/download/11.2.1-snapshot20211106-9.0.0-ucrt-r1/winlibs-x86_64-posix-seh-gcc-11.2.1-snapshot20211106-mingw-w64-9.0.0-r1.zip"
      version: "11.2.1"
      extension: ".zip"
    }
    unpack_archive: true
  }
}

upload {
  pkg_prefix: "infra/3pp/build_support"
}
