create {
  source {
    script {
      name: "fetch.py"
      use_fetch_raw_workflow: true
    }
    unpack_archive: true
  }
}

upload {
  pkg_prefix: "tools"
  universal: true
}
