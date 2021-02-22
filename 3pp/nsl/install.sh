#!/bin/bash
# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

# Generating the configure script for libnsl requires pkg-config, which
# is present in the dockcross image, but only for automake 1.9. So, we
# run custom commands instead of autogen.sh.
rm -fv ltmain.sh config.sub config.guess config.h.in
aclocal-1.9 -I m4
autoheader
libtoolize --automake --copy
automake-1.9 --add-missing --copy --force
autoconf

./configure --disable-shared \
  --prefix "$PREFIX" \
  --host "$CROSS_TRIPLE"
make install -j $(nproc)
