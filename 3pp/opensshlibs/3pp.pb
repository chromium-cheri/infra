# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

create {
  platform_re: "linux-.*|mac-.*"

  source {
    url {
      download_url: "https://cdn.openbsd.org/pub/OpenBSD/OpenSSH/portable/openssh-9.7p1.tar.gz"
      version: "9.7.1"
    }
    unpack_archive: true
  }

  build {
    tool: "tools/sed"
    dep: "static_libs/openssl"
    dep: "static_libs/zlib"
  }
}

create {
  platform_re: "windows-.*"

  source {
    git {
      repo: "https://github.com/PowerShell/openssh-portable.git"
      tag_pattern: "v%s"
    }
  }

  build {
    dep: "static_libs/openssl"
    dep: "static_libs/zlib"
    install: "install_win.sh"
  }
}

upload { pkg_prefix: "static_libs" }
