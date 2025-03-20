create {
  platform_re: "linux-amd64|mac-.*"
  source {
    url {
      download_url: " https://ftp.postgresql.org/pub/source/v17.4/postgresql-17.4.tar.gz"
      version: "17.4.0"
    }
    unpack_archive: true
    patch_version: "chromium.1"
  }
  build {
    tool: "tools/ed"
    tool: "tools/texinfo"
    tool: "tools/sed"
  }

  package {
    version_file: ".versions/postgres.version"
  }
}
