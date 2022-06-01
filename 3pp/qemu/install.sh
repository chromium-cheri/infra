#!/bin/bash
# Copyright 2022 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e # Exit immediately if a command exits with a non-zero status.
set -x # Print commands and their arguments as they are executed.
set -o pipefail

PREFIX="$1"
DEPS="$2"

EXTRA_CFLAGS="-I${DEPS}/include/pixman-1"

export PKG_CONFIG_PATH="${PKG_CONFIG_PATH}:${DEPS}/lib/pkgconfig"

./configure --prefix="${PREFIX}" --without-default-features --enable-kvm --enable-tools --static \
  --target-list=x86_64-softmmu,arm-softmmu,aarch64-softmmu --extra-ldflags="-L${DEPS}/lib -Wl,--verbose -Wl,-Bdynamic,-lc,-lgcc_s -Wl,-Bstatic" --extra-cflags="${EXTRA_CFLAGS}" || true

cat ./build/config.log
ldconfig -p
cat ./build/meson-logs/meson-log.txt

make install -j $(nproc) VERBOSE=1

ldd ${PREFIX}/bin/qemu-system-x86_64
