#!/bin/bash
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e # Exit immediately if a command exits with a non-zero status.
set -x # Print commands and their arguments as they are executed.
set -o pipefail

PREFIX="$1"
DEPS="$2"
PATH=$PATH:$DEPS/bin
export AL_OPTS="$AL_OPTS -I/usr/share/aclocal"
./autogen.sh
./configure --prefix=${PREFIX} \
  --disable-all-programs \
  --enable-libuuid
make install
