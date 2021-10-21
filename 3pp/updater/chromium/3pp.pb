create {
  platform_re: "mac-(amd64|arm64)"
  source { script { name: "fetch.py" }}
}

upload { pkg_prefix: "updater/chromium" }
