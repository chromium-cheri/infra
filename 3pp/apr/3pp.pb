create {
  platform_re: "mac-.*"
  source {
    url {
      # Downloading a release tarball removes the autconf and gettext dep.
      download_url: "https://archive.apache.org/dist/apr/apr-1.6.5.tar.gz"
      version: "1.6.5"
    }
    unpack_archive: true
  }

  build {}
}

upload { pkg_prefix: "static_libs" }
