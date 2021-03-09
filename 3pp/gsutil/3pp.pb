create {
  source {
    script {
      name: "fetch.py"
      use_fetch_checkout_workflow: true
    }
    unpack_archive: true
    patch_version: "cr1"
  }
}

upload {
  pkg_prefix: "tools"
  universal: true
}
