#!/usr/bin/env python
# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import json
import os
import sys
import urllib


def do_latest():
  latest_url = 'https://api.github.com/repos/google/guava/releases/latest'
  res = urllib.urlopen(latest_url)
  json_content = json.loads(res.read().decode('utf-8'))
  tag = json_content['tag_name']  # the value will be like "v30.0"
  print(tag.lstrip('v'))


def do_checkout(version, checkout_path):
  download_url = ('https://repo1.maven.org/maven2/com/google/guava/guava/'
                  '%s-android/guava-%s-android.jar' % (version, version))
  urllib.urlretrieve(download_url,
                     os.path.join(checkout_path, 'guava-android.jar'))


def main():
  ap = argparse.ArgumentParser()
  sub = ap.add_subparsers()

  latest = sub.add_parser("latest")
  latest.set_defaults(func=lambda _opts: do_latest())

  checkout = sub.add_parser("checkout")
  checkout.add_argument("checkout_path")
  checkout.set_defaults(func=lambda opts: do_checkout(
      os.environ['_3PP_VERSION'], opts.checkout_path))

  opts = ap.parse_args()
  return opts.func(opts)


if __name__ == '__main__':
  sys.exit(main())
