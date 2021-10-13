create {
  platform_re: "mac-amd64"
  source { script { name: "fetch_amd64.sh" }}
}

create {
  platform_re: "mac-arm64"
  source { script { name: "fetch_arm64.sh" }}
}

upload { pkg_prefix: "updater/chromium" }
