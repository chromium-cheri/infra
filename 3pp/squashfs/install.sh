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
gcc --version
cd squashfs-tools
make -j $(nproc)
