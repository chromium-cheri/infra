#!/usr/bin/env python3
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import json
import os
import urllib
import requests


def do_latest():
  print(
      json.load(
          urllib.request.urlopen(
              'https://api.github.com/repos/zephyrproject-rtos/sdk-ng/releases/latest'
          ))['tag_name'].lstrip('v'))


_PLATFORMS = {
    'linux-x86_64': 'linux-x86_64',
    'linux-aarch64': 'linux-aarch64',
    'mac-x86_64': 'macos-x86_64',
    'mac-aarch64': 'macos-aarch64',
    'windows-x86_64': 'windows-x86_64',
}


def get_download_url(version, platform):
  if platform not in _PLATFORMS:
    raise ValueError('unsupported platform {}'.format(platform))

  extension = '.7z' if 'windows' in platform else '.tar.xz'

  url = ('https://github.com/zephyrproject-rtos/sdk-ng/releases/download/'
         'v{version}/zephyr-sdk-{version}_{platform}{extension}').format(
             version=version,
             platform=_PLATFORMS[platform],
             extension=extension,
         )

  manifest = {
      'url': [url],
      'ext': extension,
  }

  print(json.dumps(manifest))


def main():
  ap = argparse.ArgumentParser()
  sub = ap.add_subparsers()

  latest = sub.add_parser("latest")
  latest.set_defaults(func=lambda _opts: do_latest())

  download = sub.add_parser("get_url")
  download.set_defaults(func=lambda _opts: get_zephyr_sdk_url(
      os.environ['_3PP_VERSION'], os.environ['_3PP_PLATFORM']))

  opts = ap.parse_args()
  opts.func(opts)


if __name__ == '__main__':
  main()
