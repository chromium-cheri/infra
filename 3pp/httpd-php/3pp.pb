create {
  platform_re: "mac-.*"
  source {
    script { name: "fetch.py" }
    unpack_archive: false
    patch_dir: "patches"
  }
}

upload { pkg_prefix: "tools" }
