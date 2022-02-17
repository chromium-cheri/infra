#!/bin/bash
# Copyright 2022 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

./configure --prefix="${PREFIX}" --disable-md2man --disable-openssl --disable-xxhash --disable-zstd --disable-lz4
make -j $(nproc) LDFLAGS=-static
make install
