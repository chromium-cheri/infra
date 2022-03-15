create {
  platform_re: "mac-.*"
  source {
    script { name: "fetch.py" }
    unpack_archive: false
  }
  build {
    tool: "tools/autoconf"
  }
}

create {
  platform_re: "linux-amd64"
  source {
    script { name: "fetch.py" }
    unpack_archive: false
  }
  build {
    install: "install_linux.sh"
  }
}

upload { pkg_prefix: "tools" }
