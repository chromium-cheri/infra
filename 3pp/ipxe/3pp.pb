create {
  platform_re: "linux-amd64"
  source {
    git {
      repo: "https://github.com/ipxe/ipxe.git"
      tag_pattern: "v%s"
    }
    patch_version: "chromium.0"
    unpack_archive: true
  }
  build {}
}

upload { pkg_prefix: "tools" }
