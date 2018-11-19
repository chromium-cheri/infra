#!/usr/bin/env python
# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""This is script to upload ninja_log from googler."""

import argparse
import sys

import httplib2

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--server',
                        default='chromium-build-stats-staging.appspot.com',
                        help='ninja log uploaded server.')
    parser.add_argument('--ninjalog', required=True,
                        help='uploaded ninjalog file')
    args = parser.parse_args()

    h = httplib2.Http()
    with open(args.ninjalog) as f:
        h.request('https://'+args.server+'/upload_ninja_log/', "POST",
                  body=f.read())

if '__main__' == __name__:
    sys.exit(main())
