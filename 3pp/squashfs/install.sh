#!/bin/bash
# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

echo "************"
which gcc
ls /usr/bin |grep gcc 
echo "************"
gcc --version
if command -v gcc-6 > /dev/null; then
  export CC=gcc-6
elif command -v gcc-4.9 > /dev/null; then
  export CC=gcc-4.9
fi

gcc --version
cd squashfs-tools
make install -j $(nproc)
