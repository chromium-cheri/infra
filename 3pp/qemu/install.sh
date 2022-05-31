#!/bin/bash
# Copyright 2022 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e # Exit immediately if a command exits with a non-zero status.
set -x # Print commands and their arguments as they are executed.
set -o pipefail

PREFIX="$1"
DEPS="$2"

CFLAGS="-I${DEPS}/include/pixman-1 -Wl,-Bdynamic -lc"

export PKG_CONFIG_PATH="${PKG_CONFIG_PATH}:${DEPS}/lib/pkgconfig"

./configure --prefix="${PREFIX}" --without-default-features --enable-kvm --enable-tools \
  --target-list=x86_64-softmmu,arm-softmmu,aarch64-softmmu --extra-ldflags="-L${DEPS}/lib" \
  --extra-cflags="${CFLAGS}"|| true

cat ./build/config.log
cat ./build/meson-logs/meson-log.txt
tree ${PREFIX}
ldd ${PREFIX}/bin/qemu-system-x86_64
ldd ${PREFIX}/bin/qemu-system-arm
ldd ${PREFIX}/bin/qemu-system-aarch64

make install -j $(nproc)
