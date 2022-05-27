#!/bin/bash
# Copyright 2022 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e # Exit immediately if a command exits with a non-zero status.
set -x # Print commands and their arguments as they are executed.
set -o pipefail

PREFIX="$1"
DEPS="$2"

./configure --prefix="$PREFIX" --static --without-default-features --enable-kvm \
  --target-list=x86_64-softmmu,arm-softmmu,aarch64-softmmu --extra-ldflags="-L/lib64 -L${DEPS}/lib -L/usr/lib64 -lc" || true

cat ./build/config.log

find / -name libc.so

make install -j $(nproc)
