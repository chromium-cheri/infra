#!/usr/bin/env python3
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import json
import os
import sys

VERSION = '7.25.0'


def do_latest():
  print(VERSION)


def get_download_url(version, platform):
  if platform == 'linux-amd64':
    url = ('https://apt.puppetlabs.com/pool/jammy/puppet7/p/puppet-agent/'
           'puppet-agent_{version}-1jammy_amd64.deb'.format(version=version,))
    manifest = {
        'url': [url],
        'ext': '.deb',
    }
  elif platform == 'windows-386':
    url = ('https://downloads.puppetlabs.com/windows/puppet7/'
           'puppet-agent-{version}-x86.msi'.format(version=version,))
    manifest = {
        'url': [url],
        'ext': '.msi',
    }
  elif platform in ['windows-amd64', 'windows-arm64']:
    url = ('https://downloads.puppetlabs.com/windows/puppet7/'
           'puppet-agent-{version}-x64.msi'.format(version=version,))
    manifest = {
        'url': [url],
        'ext': '.msi',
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
