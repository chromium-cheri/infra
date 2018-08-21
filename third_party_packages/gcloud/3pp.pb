create {
  source {
    script { name: "fetch.py" }
    patch_version: "chromium0"
  }
}

upload { pkg_prefix: "infra" }
