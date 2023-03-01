create {
  platform_re: "linux-amd64|mac-.*"
  source {
    script { name: "fetch.py" }
    unpack_archive: false
    patch_version: "chromium.2"
  }
  build {
    tool: "tools/autoconf"
    tool: "tools/sed"
  }
}

create {
  platform_re: "win.*"
  source {
    script { name: "fetch_win.py" }
    unpack_archive: false
    patch_version: "chromium.4"
  }
  build {
    tool: "tools/autoconf"
    tool: "tools/sed"
    tool: "tools/cmake"
  }
}

upload { pkg_prefix: "tools" }
