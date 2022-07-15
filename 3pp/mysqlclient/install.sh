#!/bin/bash
# Copyright 2022 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

export CFLAGS="${CFLAGS} -fPIC"
mkdir build
cmake \
  -Bbuild
  -DWITH_UNIT_TESTS=OFF \
  -DWITHOUT_SERVER=ON \
  -DWITH_BOOST=boost \
  -DDEFAULT_CHARSET=utf8mb4 \
  -DDEFAULT_COLLATION=utf8mb4_general_ci \
  -DWITH_EDITLINE=system \
  -DWITH_FIDO=system \
  -DWITH_LIBEVENT=system \
  -DWITH_ZLIB=system \
  -DWITH_ZSTD=system \
  -DWITH_SSL=yes \
  -DCMAKE_INSTALL_PREFIX=${PREFIX}

cd build
make -j $(nproc) install


  
  
