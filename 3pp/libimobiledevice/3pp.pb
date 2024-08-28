# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

create {
  platform_re: "mac-.*"
  source {
    git {
      repo: "https://github.com/libimobiledevice/libimobiledevice.git"
      tag_pattern: "%s"
    }
  }
  build {
    tool: "tools/autoconf"
    tool: "tools/automake"
    tool: "tools/libtool"
    tool: "tools/sed"
    dep: "static_libs/libusbmuxd"
    dep: "static_libs/openssl"
  }
}

upload { pkg_prefix: "tools" }
