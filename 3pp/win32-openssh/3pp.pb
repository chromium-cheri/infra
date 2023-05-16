create {
  platform_re: "windows-386"
  source {
    url {
      download_url: "https://github.com/PowerShell/Win32-OpenSSH/releases/download/v9.2.2.0p1-Beta/OpenSSH-Win32-v9.2.2.0.msi"
      version: "v9.2.2.0p1-Beta"
      extension: ".msi"
    }
  }
}

create {
  platform_re: "windows-amd64"
  source {
    url {
      download_url: "https://github.com/PowerShell/Win32-OpenSSH/releases/download/v9.2.2.0p1-Beta/OpenSSH-Win64-v9.2.2.0.msi"
      version: "v9.2.2.0p1-Beta"
      extension: ".msi"
    }
  }
}

create {
  platform_re: "windows-arm64"
  source {
    url {
      download_url: "https://github.com/PowerShell/Win32-OpenSSH/releases/download/v9.2.2.0p1-Beta/OpenSSH-ARM64-v9.2.2.0.msi"
      version: "v9.2.2.0p1-Beta"
      extension: ".msi"
    }
  }
}

upload {
  pkg_prefix: "tools"
}
