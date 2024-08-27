#!/bin/bash
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e # Exit immediately if a command exits with a non-zero status.
set -x # Print commands and their arguments as they are executed.
set -o pipefail

PREFIX="$1"
DEPS_PREFIX="$2"

_CONFIG_ARGS=(
  "--disable-shared"
  "--prefix=${PREFIX}"
  "--with-openssldir=${DEPS_PREFIX}"
  "LDFLAGS=-L${DEPS_PREFIX}/lib"
  "CFLAGS=-O2"
  # "-Wno-unused-command-line-argument"
)

if [[ -n "${CROSS_TRIPLE}" ]]; then
  _CONFIG_ARGS=( "${_CONFIG_ARGS[@]}" "--host=${CROSS_TRIPLE}" )
fi

export LIBRARY_PATH="${DEPS_PREFIX}/lib"

./autogen.sh "${_CONFIG_ARGS[@]}" || cat config.log

make -j $(nproc) install
