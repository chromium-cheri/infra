# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

create {
  platform_re: "linux-.*|mac-.*|windows-amd64"
  source {
    git {
      repo: "https://github.com/google/hiba.git"
      tag_pattern: "v%s"
    }
    patch_version: "chromium.1"
  }
  build {
    tool: "tools/autoconf"
    tool: "tools/automake"
    tool: "tools/libtool"
    dep: "static_libs/opensshlibs"
    dep: "static_libs/openssl"
    dep: "static_libs/zlib"
  }
}

create {
  platform_re: "windows-.*"
  source {
    git {
      repo: "https://github.com/google/hiba.git"
      tag_pattern: "v%s"
    }
  }
  build {
    dep: "static_libs/opensshlibs"
    dep: "static_libs/openssl"
    dep: "static_libs/zlib"
  }
}

upload { pkg_prefix: "tools" }
