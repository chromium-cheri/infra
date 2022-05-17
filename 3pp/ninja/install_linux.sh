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
CFLAGS="--sysroot=$(pwd)/chromium_build/linux/debian_bullseye_amd64-sysroot"
LDFLAGS="--sysroot=$(pwd)/chromium_build/linux/debian_bullseye_amd64-sysroot"
env

./configure.py --bootstrap
if [[ $_3PP_PLATFORM == windows* ]]; then
  cp ninja.exe "$PREFIX"
else
  cp ninja "$PREFIX"
fi
