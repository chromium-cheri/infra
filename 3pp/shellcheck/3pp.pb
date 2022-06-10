# For Linux and Mac the download is a self-contained executable, not
# packaged in a tarball or zipfile. For Windows the download is a
# zipfile containing a self-contained executable. This explains the
# different configs for the different platforms.

create {
  platform_re: "linux-(amd64|arm64)|mac-amd64"
  source {
    script { name: "fetch.py" }
  }

  build {}

  package {
    version_file: ".versions/shellcheck.version"
  }
}

upload { pkg_prefix: "tools" }
