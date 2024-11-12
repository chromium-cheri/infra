# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Definitions of luci-go.git CI resources."""

load("//lib/infra.star", "infra")

REPO_URL = "https://chromium.googlesource.com/infra/luci/luci-go"

infra.builder(
    name = "luci-ui-promoter",
    bucket = "ci",
    executable = infra.recipe("luci_ui_promoter", use_python3 = True),
    os = "Ubuntu-22.04",
    triggered_by = [
        luci.gitiles_poller(
            name = "infradata-gae-poller",
            bucket = "ci",
            repo = "https://chrome-internal.googlesource.com/infradata/gae",
            path_regexps = ["apps/luci-milo/channels[.]json"],
        ),
    ],
    notifies = [
        luci.notifier(
            name = "luci-ui-promoter-notify",
            on_failure = True,
            notify_emails = [
                "weiweilin@google.com",
                "chops-luci-test@google.com",
            ],
        ),
    ],
)
