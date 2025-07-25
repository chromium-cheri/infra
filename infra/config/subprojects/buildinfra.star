# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Definitions of https://chromium.googlesource.com/build.git CI resources."""

load("//lib/infra.star", "infra")

REPO_URL = "https://chromium.googlesource.com/build"

infra.console_view(
    # build is already taken by chromium/tools/build.git.
    # This disambiguation will result in the console URL:
    # https://ci.chromium.org/p/infra/g/buildinfra/console
    name = "buildinfra",
    title = "build repository console",
    repo = REPO_URL,
)
infra.cq_group(
    name = "buildinfra",
    repo = REPO_URL,
)

def try_builder(name, os):
    infra.builder(
        name = name,
        bucket = "try",
        executable = infra.recipe(
            "build_repo_trybot",
            use_python3 = True,
        ),
        os = os,
    )
    luci.cq_tryjob_verifier(
        builder = name,
        cq_group = "buildinfra",
    )

try_builder(name = "buildinfra-try-linux", os = "Ubuntu-22.04")
try_builder(name = "buildinfra-try-mac", os = "Mac-11")
try_builder(name = "buildinfra-try-win", os = "Windows-10")

# TODO(b/430465992): presubmit builder?
# should it follow luci-go style of presubmit in the recipe
# https://source.chromium.org/chromium/infra/infra_superproject/+/main:infra/recipes/recipes/luci_go.py;l=125;drc=27612d94b243890a5db74545bb226a69355493d6
# or should it follow infra/infra style of calling build.presubmit?
# https://source.chromium.org/chromium/infra/infra_superproject/+/main:infra/infra/config/subprojects/infra.star;l=151;drc=f89e665fa96fd41cb383b99b76b5f23bd3012395
