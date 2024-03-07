1;95;0ccreate {
  platform_re: "linux-amd64|mac-.*"
  source {
    url {
      download_url: "https://ftp.gnu.org/gnu/autoconf/autoconf-2.72.tar.gz"
      version: "2.72"
    }
    unpack_archive: true
    patch_dir: "patches"
    patch_version: "chromium.1"
  }
  build {
    tool: "tools/sed"
  }
}

upload { pkg_prefix: "tools" }
