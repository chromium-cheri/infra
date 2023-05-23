#!/usr/bin/env python3
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import json
import os
import urllib
import requests


def get_zephyr_sdk_url(version, platform):
  """
  Get URL to latest Zephyr SDK Tools

  """
  url = "https://api.github.com/repos/zephyrproject-rtos/sdk-ng/releases/latest"

  response = requests.get(url)
  name = response.json()["name"].lower().replace(" ", "-")
  target_os, target_arch = platform.split('-')
  pattern = f"{name}_{target_os}-{target_arch}.tar"

  #print(name)

  match = []
  for asset in response.json()["assets"]:
    if pattern in asset["browser_download_url"]:
      match.append(asset["browser_download_url"])

  #print(f'Found {match[0]}')
  partial_manifest = {
      'url': [f'{match[0]}'],
      'ext': 'tar.xz',
  }

  print(json.dumps(partial_manifest))


def do_latest():
  get_zephyr_sdk_url(os.environ['_3PP_VERSION'], os.environ['_3PP_PLATFORM'])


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
