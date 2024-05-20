# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

create {
  source {
    git {
      repo: "https://chromium.googlesource.com/chromiumos/chromite"
      tag_pattern: "v%s"
    }
    patch_version: "chromium.1"
  }
  build {}
}

upload {
  pkg_prefix: "chromium/third_party/chromite"
}
