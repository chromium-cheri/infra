#!/bin/bash
# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

if [[ $_3PP_TOOL_PLATFORM == $_3PP_PLATFORM ]]; then
  MAKE=ninja ./bootstrap --parallel=$(nproc) -- \
  -DCMAKE_BUILD_TYPE=Release \
  -DCMAKE_INSTALL_PREFIX="$PREFIX" \
  -DCMAKE_USE_OPENSSL=OFF \
  "$EXTRA_CONFIGURE_ARGS"
  HOST_CMAKE="./cmake"
else
  # Use the cmake in path to bootstrap cmak'ing cmake!
  cmake \
    -GNinja \
    -DCMAKE_BUILD_TYPE=Release \
    -DCMAKE_INSTALL_PREFIX="$PREFIX" \
    -DCMAKE_USE_OPENSSL=OFF
  # Our dockcross environment should automatically set the CMAKE toolchain to
  # enable cross-compilation.
  HOST_CMAKE=cmake
fi

# Build all the stuffs.
ninja -j "$(nproc)" all

$HOST_CMAKE -P cmake_install.cmake
