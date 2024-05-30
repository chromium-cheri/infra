#!/bin/bash
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

./configure --enable-static --disable-shared \
  --prefix "$PREFIX" \
  --host "x86_64-pc-mingw64"
nmake -f makefile.msc
nmake install
