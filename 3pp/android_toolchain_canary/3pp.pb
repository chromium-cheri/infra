create {
  source {
    script { name: "fetch.py" }
    unpack_archive: true
  }

  build {
    install: "install.sh"
    no_toolchain: true
  }
}

upload {
  pkg_prefix: "chromium/infra/3pp/android_toolchain_canary"
  universal: true
}