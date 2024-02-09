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
from html.parser import HTMLParser
from packaging import version as pkg_version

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


class ReleaseHTMLParser(HTMLParser):
    def __init__(self):
        super().__init__()
        self.current_url = None
        self.filename_re = re.compile(
            r"renode-(\d+\.\d+\.\d+)" r"(\+\d{8}git[0-9a-f]{6,})?.linux-portable.tar.gz"
        )

    def error(self, message):
        pass

    def handle_starttag(self, tag, attrs):
        if tag != "a":
            return
        url = None
        for attr, value in attrs:
            if attr != "href":
                continue
            if self.filename_re.match(value) is None:
                continue
            url = value
        if url is None:
            return
        if self.current_url is None:
            self.current_url = url
            return
        if self._compare_versions(url):
            self.current_url = url

    @property
    def version(self):
        if self.current_url is None:
            return ""
        match = self.filename_re.match(self.current_url)
        version = match.group(1)
        if match.group(2):
            version += match.group(2)
        return version

    def _compare_versions(self, new_url):
        current_version_match = self.filename_re.match(self.current_url)
        new_version_match = self.filename_re.match(new_url)

        current_version = current_version_match.group(1)
        new_version = self.filename_re.match(new_url).group(1)

        if current_version_match.group(2):
            current_version += current_version_match.group(2)[1:9]
        if new_version_match.group(2):
            new_version += new_version_match.group(2)[1:9]

        return pkg_version.parse(new_version) > pkg_version.parse(current_version)


def do_latest(platform):
    if not PLATFORM_RE.match(platform):
        raise ValueError("unsupported platform {}" % platform)

    page = urllib.request.urlopen("https://builds.renode.io/")
    parser = ReleaseHTMLParser()
    parser.feed(str(page.read()))
    print(parser.version)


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
