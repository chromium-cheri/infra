create {
  platform_re: "windows-.*"
  source {
    script { name: "fetch.py" }
    unpack_archive: true
  }

  build {}
}

upload { pkg_prefix: "build_support" }
