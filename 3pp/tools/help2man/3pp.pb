create {
  platform_re: "linux-.*|mac-.*",
  source {
    # Switch back to cipd source as the recipe does not support tar.xz right now
    #url {
    #  download_url: "https://ftp.gnu.org/gnu/help2man/help2man-1.47.8.tar.xz"
    #  version: "1.47.8"
    #  extension: ".tar.xz"
    #}
    cipd {
      pkg: "infra/third_party/source/help2man"
      default_version: "1.47.8"
      original_download_url: "https://ftp.gnu.org/gnu/help2man/"
    }
    unpack_archive: true
  }
  build {}
}

upload { pkg_prefix: "tools" }

