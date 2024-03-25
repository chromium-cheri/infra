#!/bin/bash
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e # Exit immediately if a command exits with a non-zero status.
set -x # Print commands and their arguments as they are executed.
set -o pipefail

PREFIX="$1"
DEPS_PREFIX="$2"

ls -l "${DEPS_PREFIX}"
ls -l "${DEPS_PREFIX}/bin"
ls -l "${DEPS_PREFIX}/include"
ls -l "${DEPS_PREFIX}/lib"

_CONFIG_ARGS=(
  "--disable-shared"
  "--with-opensshdir=${DEPS_PREFIX}/include/openssh"
  "--with-openssldir=${DEPS_PREFIX}"
  "--prefix=${PREFIX}"
)

if [[ -n "${CROSS_TRIPLE}" ]]; then
  _CONFIG_ARGS=( "${_CONFIG_ARGS[@]}" "--host=${CROSS_TRIPLE}" )
fi

_MAKE_ARGS=( install )

case "${_3PP_PLATFORM}" in
  mac-*)
    _CONFIG_ARGS=(
      "${_CONFIG_ARGS[@]}"
      "CFLAGS=-Wno-unused-command-line-argument"
    )
    _MAKE_ARGS=( "-j" "$(sysctl -n hw.logicalcpu)" "${_MAKE_ARGS[@]}" )
    export LIBRARY_PATH="${DEPS_PREFIX}/lib"
    ;;
  linux-*)
    _MAKE_ARGS=( "-j" "$(nproc)" "${_MAKE_ARGS[@]}" )
    export LIBRARY_PATH="${DEPS_PREFIX}/lib"
    export LD_LIBRARY_PATH="${DEPS_PREFIX}/lib"
    ;;
esac

./autogen.sh

./configure "${_CONFIG_ARGS[@]}" || cat config.log

make "${_MAKE_ARGS[@]}"
