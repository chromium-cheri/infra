create {
  platform_re: "windows-.*"
  source {
    script { name: "fetch.py" }
  }
  build {
    install: "install.py"
  }
}

upload { pkg_prefix: "build_support" }
