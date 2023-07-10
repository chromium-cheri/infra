# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

create {
  source {
    git {
      repo: "https://github.com/google/hiba.git"
      tag_pattern: "v%s"
    }
  }
  build {
    tool: "tools/autoconf"
    tool: "tools/automake"
    dep: "static_libs/openssl"
  }
}

upload { pkg_prefix: "tools" }
