create {
  platform_re: "mac-.*"
  source {
    script { name: "fetch.py" }
    unpack_archive: false
  }
}

upload { pkg_prefix: "tools" }
