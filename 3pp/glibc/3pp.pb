create {
  platform_re: "linux-.*"
  source {
    url {
      download_url: "https://ftp.gnu.org/gnu/glibc/glibc-2.17.tar.xz"
      version: "2.17"
    }
    unpack_archive: true
  }
  build {
  }
}

upload {pkg_prefix: "static_libs"}
