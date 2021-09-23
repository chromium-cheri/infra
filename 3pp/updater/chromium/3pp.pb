create {
  platform_re: "mac-x86_64"
  source { script { name: "fetch_x86_64.sh" }}
}

create {
  platform_re: "mac-arm64"
  source { script { name: "fetch_arm64.sh" }}
}

upload { pkg_prefix: "updater/chromium" }
