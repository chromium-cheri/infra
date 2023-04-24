#!/usr/bin/env python3
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import json


def do_latest():
  print('5.2.1-2')


def get_download_url():
  
  packages = [
      "gawk-5.1.1-1-x86_64.pkg.tar.zst",
      "libintl-0.21-2-x86_64.pkg.tar.zst",
      "libreadline-8.2.001-3-x86_64.pkg.tar.zst",
      "mpfr-4.1.0-1-x86_64.pkg.tar.zst",
      "bash-5.2.015-1-x86_64.pkg.tar.zst",
      "gcc-libs-11.3.0-3-x86_64.pkg.tar.zst",
      "libiconv-1.17-1-x86_64.pkg.tar.zst",
      "ncurses-6.4-1-x86_64.pkg.tar.zst",
      "gmp-6.2.1-2-x86_64.pkg.tar.zst",
  ]
  # Note: windows-arm64 will package the windows-amd64 build.
  url_prefix = "https://repo.msys2.org/msys/x86_64/"
  urls = [url_prefix + p for p in packages]

  partial_manifest = {
      'url': urls,
      'name': packages,
      'ext': '.tar.zst',
  }
  print(json.dumps(partial_manifest))


def main():
  ap = argparse.ArgumentParser()
  sub = ap.add_subparsers()

  latest = sub.add_parser("latest")
  latest.set_defaults(func=lambda _opts: do_latest())

  download = sub.add_parser("get_url")
  download.set_defaults(func=lambda _opts: get_download_url())

  opts = ap.parse_args()
  opts.func(opts)


if __name__ == '__main__':
  main()
