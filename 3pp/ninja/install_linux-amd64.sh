#!/bin/bash
# Copyright 2022 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"
BASEDIR="/work/checkout"

# Fetch Chromium's sysroot
git clone https://chromium.googlesource.com/chromium/src/build chromium_build
./chromium_build/linux/sysroot_scripts/install-sysroot.py --arch=x64
SYSROOT="${BASEDIR}/chromium_build/linux/debian_bullseye_amd64-sysroot"
LIB_PATH="${SYSROOT}/usr/lib/x86_64-linux-gnu"
INCLUDE_PATH="${SYSROOT}/usr/include/x86_64-linux-gnu"

CFLAGS="--sysroot=${SYSROOT} -I${INCLUDE_PATH}" \
LDFLAGS="--sysroot=${SYSROOT} -B${LIB_PATH}" \
  ./configure.py --bootstrap
cp ninja "$PREFIX"
