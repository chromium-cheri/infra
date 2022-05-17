#!/bin/bash
# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

# Fetch Chromium's sysroot
git clone https://chromium.googlesource.com/chromium/src/build chromium_build
./chromium_build/linux/sysroot_scripts/install-sysroot.py --arch=x64
sysroot="$(pwd)/chromium_build/linux/debian_bullseye_amd64-sysroot"
lib_path="${sysroot}/usr/lib/x86_64-linux-gnu"
include_path="${sysroot}/usr/include/x86_64-linux-gnu"

CFLAGS="--sysroot=${sysroot} -I${include_path}" \
LDFLAGS="--sysroot=${sysroot} -B${lib_path}" \
  ./configure.py --bootstrap
cp ninja "$PREFIX"
