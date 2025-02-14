# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

create {
  platform_re: "linux-.*"
  source {
    url {
      download_url: "https://github.com/dominikh/go-tools/releases/download/2025.1/staticcheck_linux_386.tar.gz"
      version: "2025.1 (0.6.0)"
    }
    unpack_archive: true
  }
}

upload { pkg_prefix: "tools" }
