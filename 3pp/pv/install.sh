#!/bin/bash
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

if ! ./configure CFLAGS="-O2 -pipe" LDFLAGS="-s"; then
  cat config.log
  exit 1
fi
make -j $(nproc)
cp pv "${PREFIX}/"
chmod a+rx "${PREFIX}/pv"
