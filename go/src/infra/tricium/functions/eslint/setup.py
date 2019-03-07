#!/usr/bin/env python
# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Fetches dependencies (node, eslint) for the eslint analyzer."""

import os
import shutil
import subprocess
import sys
import tarfile
import urllib2

NODE_VERSION = '8.12.0'


def main():
    # Download a pinned version of node.js.
    #
    # The downloaded Node binary is platform-specific; it's important that the
    # platform here matches the platform where the ESLint analyzer is run.
    url = 'https://nodejs.org/dist/v{0}/node-v{0}-linux-x64.tar.gz'.format(
        NODE_VERSION)
    archive_name = 'node.tar.gz'
    with open(archive_name, 'wb') as f:
        content = urllib2.urlopen(url).read()
        f.write(content)

    # Unzip the resulting archive.
    try:
        tar = tarfile.open(archive_name, 'r:gz')
        tar.extractall()
        tar.close()
    except tarfile.ReadError:
        print('Error trying to read {0}.'.format(archive_name))
        sys.exit(1)

    # Rename the directory.
    if os.path.isdir('node'):
        print('node/ already exists; removing.')
        shutil.rmtree('node')
    dirname = 'node-v{0}-linux-x64'.format(NODE_VERSION)
    os.rename(dirname, 'node')

    # Run npm install to get eslint and all other dependencies.
    try:
        subprocess.check_call([
            'node/bin/node',
            'node/lib/node_modules/npm/bin/npm-cli.js',
            'install',
        ])
    except subprocess.CalledProcessError:
        print('Failed in installing eslint dependencies.')
        sys.exit(1)
    except OSError:
        print('Wrong binary format for the current architecture.')
        sys.exit(1)
    sys.exit(0)


if __name__ == '__main__':
    main()
