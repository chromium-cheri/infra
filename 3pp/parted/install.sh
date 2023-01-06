#!/bin/bash
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e # Exit immediately if a command exits with a non-zero status.
set -x # Print commands and their arguments as they are executed.
set -o pipefail

PREFIX="$1"
DEPS="$2"
export PATH=$PATH:$DEPS/bin
export LDFLAGS="$LDFLAGS -L$DEPS/lib"
export CFLAGS="$CFLAGS -I$DEPS/include"
#export PKG_CONFIG_PATH=$PKG_CONFIG_PATH:$DEPS/lib/pkgconfig
export LD_LIBRARY_PATH=$LD_LIBRARY_PATH:"$DEPS/lib"
export ACLOCAL_FLAGS="$ACLOCALFLAGS -I/usr/share/aclocal"
#cp /usr/share/aclocal/pkg.m4 m4/
grep -r "PKG_CHECK_MODULES"
./bootstrap
grep -r "PKG_CHECK_MODULES"
./configure --prefix=${PREFIX} \
  --disable-device-mapper \
  --without-readline \
  --disable-shared \
  --enable-static
make install -j$(nproc)
