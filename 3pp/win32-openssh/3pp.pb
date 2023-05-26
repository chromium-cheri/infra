create {
  platform_re: "windows-.*"
  source {
    git {
      repo: "https://github.com/PowerShell/Win32-OpenSSH"
      tag_pattern: "v%s",
    }
  }
}

upload { pkg_prefix: "tools" }