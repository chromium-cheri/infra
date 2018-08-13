create {
  source { script { name: "fetch.py" } }

  patch_version: "chromium0"
}

upload { cipd { pkg_prefix: "infra" }}
