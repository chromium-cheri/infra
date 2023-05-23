#!/usr/bin/env python3
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import json
import os
import urllib


def get_zephyr_sdk_url():
  """
  Get URL to latest Zephyr SDK Tools

  """
  url = "https://api.github.com/repos/zephyrproject-rtos/sdk-ng/releases/latest"

  response = requests.get(url)
  name = response.json()["name"].lower().replace(" ", "-")
  arch = platform.machine()
  system = platform.system().lower()
  pattern = f"{name}_{system}-{arch}.tar.gz"

  match = []
  for asset in response.json()["assets"]:
    if pattern in asset["browser_download_url"]:
      match.append(asset["browser_download_url"])

  return match[0]


def main():
  ap = argparse.ArgumentParser()
  sub = ap.add_subparsers()

  download = sub.add_parser("get_url")
  download.set_defaults(get_zephyr_sdk_url())

  opts = ap.parse_args()
  opts.func(opts)


if __name__ == '__main__':
  main()
