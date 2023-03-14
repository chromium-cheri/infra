create {
  platform_re: "linux-amd64"
  source {
    git {
      repo: "https://github.com/ipxe/ipxe.git"
    }
    unpack_archive: true
    patch_version: "chromium.0"
  }
  build {
    tool: "tools/ipxe"
}

upload { pkg_prefix: "tools" }
