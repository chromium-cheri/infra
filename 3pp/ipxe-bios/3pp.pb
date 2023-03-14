create {
  platform_re: "linux-amd64"
  source {
    url {
    download_url: "https://tukaani.org/xz/xz-5.4.1.tar.gz"
    version: "5.4.1"
    extension: "tar.gz"
    }
  unpack_archive: true
  }

  source {
    git {
      repo: "https://github.com/ipxe/ipxe.git"
      tag_pattern: "v%s"
    }
    patch_version: "chromium.0"
  }

  build {}
}

upload { pkg_prefix: "tools/ipxe-efi" }
