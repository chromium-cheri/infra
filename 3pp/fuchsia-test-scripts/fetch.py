#!/usr/bin/env python3
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import json
import os
import urllib.request

_COMMITS_URL = ('https://api.github.com/repos/chromium/chromium/commits'
                '?per_page=1')
_ARCHIVE_URL = ('https://chromium.googlesource.com/chromium/src/+archive/'
                '{}/build/fuchsia.tar.gz')


def get_last_commit():
  """Returns the last commit from the github chromium mirror."""
  return json.load(urllib.request.urlopen(_COMMITS_URL))[0]['sha']


def do_latest():
  print(get_last_commit())


def get_download_url(sha):
  partial_manifest = {
      'url': [_ARCHIVE_URL.format(sha)],
      'ext': '.tar.gz',
  }
  print(json.dumps(partial_manifest))


def main():
  ap = argparse.ArgumentParser()
  sub = ap.add_subparsers()

  latest = sub.add_parser("latest")
  latest.set_defaults(func=lambda _opts: do_latest())

  download = sub.add_parser("get_url")
  download.set_defaults(func=lambda _opts: get_download_url(get_last_commit()))

  opts = ap.parse_args()
  opts.func(opts)


if __name__ == '__main__':
  main()
