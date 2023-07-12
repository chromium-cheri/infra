#!/usr/bin/env python3
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import json
import os
import sys

VERSION = '7.25.0'

_EXTENSION = {
    'linux': '.deb',
    'mac': '.dmg',
    'windows': '.msi',
}

_PLATFORMS = {
    'linux-amd64': 'amd64',
    'mac-amd64': 'x86_64',
    'mac-arm64': 'arm64',
    'windows-386': 'x86',
    'windows-amd64': 'x64',
    'windows-arm64': 'x64',
}


def do_latest():
  print(VERSION)


def get_download_url(version, platform):
  if platform not in _PLATFORMS:
    raise ValueError('unsupported platform {}'.format(platform))

  extension = _EXTENSION[platform.split('-')[0]]

  if platform == 'linux-amd64':
    url = ('https://apt.puppetlabs.com/pool/jammy/puppet7/p/puppet-agent/'
           'puppet-agent_{version}-1jammy_{platform}{extension}'.format(
               version=version,
               platform=_PLATFORMS[platform],
               extension=_EXTENSION[extension],
           ))
    manifest = {
        'url': [url],
        'ext': _EXTENSION[extension],
    }
  elif platform == 'mac-amd64':
    url = []
    for osrelease in ['10.14', '10.15', '11', '12']:
      if osrelease == '10.14':
        version = '7.9.0'
      elif osrelease == '10.15':
        version = '7.24.0'
      else:
        version = VERSION
      url += ('https://downloads.puppetlabs.com/mac/puppet7/'
              '{osrelease}/{platform}/puppet-agent-{version}-1.'
              'osx{osrelease}{extension}'.format(
                  osrelease=osrelease,
                  platform=_PLATFORMS[platform],
                  version=version,
                  extension=_EXTENSION[extension],
              ))
    manifest = {
        'url': url,
        'ext': _EXTENSION[extension],
    }
  elif platform == 'mac-arm64':
    url = []
    for osrelease in ['11', '12']:
      url += ('https://downloads.puppetlabs.com/mac/puppet7/'
              '{osrelease}/{platform}/puppet-agent-{version}-1.'
              'osx{osrelease}{extension}'.format(
                  osrelease=osrelease,
                  platform=_PLATFORMS[platform],
                  version=VERSION,
                  extension=_EXTENSION[extension],
              ))
    manifest = {
        'url': url,
        'ext': _EXTENSION[extension],
    }
  elif platform in ['windows-386', 'windows-amd64', 'windows-arm64']:
    url = ('https://downloads.puppetlabs.com/windows/puppet7/'
           'puppet-agent-{version}-{platform}{extension}'.format(
               version=version,
               platform=_PLATFORMS[platform],
               extension=_EXTENSION[extension],
           ))
    manifest = {
        'url': [url],
        'ext': _EXTENSION[extension],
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
