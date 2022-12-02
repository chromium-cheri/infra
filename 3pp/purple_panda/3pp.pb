create {
  platform_re: "mac-arm64"

  source {
    script { name: "fetch.py" }

  unpack_archive: false
  } 
  
  build {
  	install: "install.sh"
  }
}

upload { pkg_prefix: "tools" }