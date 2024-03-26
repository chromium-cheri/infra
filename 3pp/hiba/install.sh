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
  "--with-opensshdir=${DEPS_PREFIX}/include/openssh"
  "--with-openssldir=${DEPS_PREFIX}"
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
    ;;
  linux-*)
    _MAKE_ARGS=( "-j" "$(nproc)" "${_MAKE_ARGS[@]}" )
    case "${_3PP_PLATFORM}" in
      linux-amd64)
        _MAKE_ARGS=( "V=1" "${_MAKE_ARGS[@]}" )
        _CONFIG_ARGS=(
          "${_CONFIG_ARGS[@]}"
          "CFLAGS=-D_BSD_SOURCE -D_POSIX_C_SOURCE=200809L -O2"
        )
        ;;
      linux-arm*)
        _CONFIG_ARGS=(
          "${_CONFIG_ARGS[@]}"
          "CFLAGS=-O2"
          "LDFLAGS=-L${DEPS_PREFIX}/lib"
        )
        ;;
      esac
    ;;
esac

export LIBRARY_PATH="${DEPS_PREFIX}/lib"

./autogen.sh
./configure "${_CONFIG_ARGS[@]}" || cat config.log
make "${_MAKE_ARGS[@]}"
