create {
  source {
    script { name: "fetch.py" }
    patch_version: "chromium0"
    unpack_archive: true
  }
  build {}
}

upload {
  pkg_prefix: "infra"
  universal: true
}
