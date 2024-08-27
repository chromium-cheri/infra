# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

create {
  source {
    git {
      repo: "https://github.com/google/copybara.git"
      fixed_commit: "97a24b919365c51e76d96979507003c6d3f1f59c"
    }
    patch_version: "cr0"
  }
  build {
    install: "install.sh"
    external_tool: [
      "infra/3pp/tools/bazel_bootstrap/linux-amd64@3@7.3.0.1",
      "chromium/third_party/jdk"
    ]
  }
}

upload {
  universal: true
  pkg_prefix: "tools"
}
