# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Definitions of https://chromium.googlesource.com/build.git CI resources."""

load("//lib/infra.star", "infra")

REPO_URL = "https://chromium.googlesource.com/build"

# build is already taken by chromium/tools/build.git.
# This disambiguation will result in the console URL:
# https://ci.chromium.org/p/infra/g/chromium-build/console
CONSOLE_NAME = "chromium-build"
CQ_GROUP_NAME = "chromium-build"
BUILDER_PREFIX = "chromium-build"

infra.console_view(
    name = CONSOLE_NAME,
    title = "build repository console",
    repo = REPO_URL,
)
infra.cq_group(
    name = CQ_GROUP_NAME,
    repo = REPO_URL,
)

def try_builder(
        name,
        os,
        cpu = None,
        recipe = None,
        disable_reuse = None,
        experiment_percentage = None,
        owner_whitelist = None,
        mode_allowlist = None,
        properties = None,
        caches = None,
        in_cq = True,
        location_filters = None):
    infra.builder(
        name = name,
        bucket = "try",
        executable = infra.recipe(
            recipe or "build_repo_trybot",
            use_python3 = True,
        ),
        os = os,
        cpu = cpu,
        properties = properties,
        caches = caches,
    )
    if in_cq:
        luci.cq_tryjob_verifier(
            builder = name,
            cq_group = CQ_GROUP_NAME,
            disable_reuse = disable_reuse,
            experiment_percentage = experiment_percentage,
            location_filters = location_filters,
            owner_whitelist = owner_whitelist,
            mode_allowlist = mode_allowlist,
        )

try_builder(name = "%s-try-linux" % BUILDER_PREFIX, os = "Ubuntu-22.04")
try_builder(name = "%s-try-mac" % BUILDER_PREFIX, os = "Mac-10.15")
try_builder(name = "%s-try-win" % BUILDER_PREFIX, os = "Windows-10")

# TODO(b/430465992): presubmit builder?
# should it follow luci-go style of presubmit in the recipe
# https://source.chromium.org/chromium/infra/infra_superproject/+/main:infra/recipes/recipes/luci_go.py;l=125;drc=27612d94b243890a5db74545bb226a69355493d6
# or should it follow infra/infra style of calling build.presubmit?
# https://source.chromium.org/chromium/infra/infra_superproject/+/main:infra/infra/config/subprojects/infra.star;l=151;drc=f89e665fa96fd41cb383b99b76b5f23bd3012395
