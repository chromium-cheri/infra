#!/usr/bin/env python3
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import json
import os
import ssl
import re
import urllib.request

import certifi

# Make sure up-to-date root certificates are used.
urllib.request.install_opener(
    urllib.request.build_opener(
        urllib.request.HTTPSHandler(
            context=ssl.create_default_context(cafile=certifi.where())
        )
    )
)

PLATFORM_RE = re.compile("linux-.*")

RELEASES = "https://builds.renode.io/renode-%s.linux-portable.tar.gz"


def get_download_url(version, platform):
    if not PLATFORM_RE.match(platform):
        raise ValueError("unsupported platform {}" % platform)

    url = RELEASES % version
    # Verify that the URL can be opened, this will throw on failure
    urllib.request.urlopen(url)

    manifest = {
        "url": [(RELEASES % version)],
        "ext": ".tar.gz",
    }
    print(json.dumps(manifest))


def do_latest(platform):
    if not PLATFORM_RE.match(platform):
        raise ValueError("unsupported platform {}" % platform)

    print("latest")


def main():
    ap = argparse.ArgumentParser()
    sub = ap.add_subparsers(dest="action", required=True)

    latest = sub.add_parser("latest")
    latest.set_defaults(func=lambda _opts: do_latest(os.environ["_3PP_PLATFORM"]))

    download = sub.add_parser("get_url")
    download.set_defaults(
        func=lambda _opts: get_download_url(
            os.environ["_3PP_VERSION"], os.environ["_3PP_PLATFORM"]
        )
    )

    opts = ap.parse_args()
    opts.func(opts)


if __name__ == "__main__":
    main()
