create {
  source { script { name: "fetch.py" } }
}

upload { cipd { pkg_prefix: "infra" }}
