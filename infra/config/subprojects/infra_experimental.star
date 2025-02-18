# Copyright 2025 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Definitions for infra/experimental.git."""

# This should equate to a no-op CQ, so that CLs can at least be submitted.
luci.cq_group(
    name = "infra_experimental",
    watch = cq.refset(
        repo = "https://chromium.googlesource.com/infra/experimental",
        refs = [r"refs/heads/main"],
    ),
)
