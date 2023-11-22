#!/usr/bin/env python3
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import json
import os
import re
import sys
import urllib.request


def do_latest():
  request = urllib.request.urlopen(
      'https://packages.vmware.com/tools/esx/latest/windows/')
  decode = request.read().decode('utf-8')
  latest = re.findall(r'<A HREF="VMware-tools-windows-(.*?).iso">',
                      str(decode))[0]
  print(latest)


_PLATFORMS = {
    'windows-386': 'x86',
    'windows-amd64': 'x64',
}

_PLATFORMS_ALT = {
    'windows-386': 'i386',
    'windows-amd64': 'x86_64',
}

_EXTENSION = {
    'windows': '.exe',
}


def get_download_url(version, platform):
  if platform not in _PLATFORMS:
    raise ValueError('unsupported platform {}'.format(platform))

  extension = _EXTENSION[platform.split('-')[0]]

  url = ('https://packages.vmware.com/tools/esx/latest/windows/{platform}/'
         'VMware-tools-{version}-{platform_alt}{extension}'.format(
             platform=_PLATFORMS[platform],
             version=version,
             platform_alt=_PLATFORMS_ALT[platform],
             extension=extension,
         ))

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
  download.set_defaults(func=lambda opts: get_download_url(
      os.environ['_3PP_VERSION'], os.environ['_3PP_PLATFORM']))

  opts = ap.parse_args()
  return opts.func(opts)


if __name__ == '__main__':
  sys.exit(main())
