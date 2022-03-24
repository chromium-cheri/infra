create {
  platform_re: "(linux|mac)-(amd64|arm64)"
  source {
    script { name: "fetch.py" }
    unpack_archive: false
    cpe_base_address: "cpe:/a:google:bazel"
  }

  build {}

  package {
    version_file: ".versions/bazel_bootstrap.version"
  }
}

create {
  platform_re: "windows-(amd64|arm64)"
  source {
    script { name: "fetch.py" }
    unpack_archive: true
    cpe_base_address: "cpe:/a:google:bazel"
  }

  package {
    version_file: ".versions/bazel_bootstrap.version"
  }
}

upload { pkg_prefix: "tools" }
