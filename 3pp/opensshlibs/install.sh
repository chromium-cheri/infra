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
  "--with-ssl-dir=${DEPS_PREFIX}"
  "--prefix=${PREFIX}"
)

if [[ -n "${CROSS_TRIPLE}" ]]; then
  _CONFIG_ARGS=( "${_CONFIG_ARGS[@]}" "--host=${CROSS_TRIPLE}" )
fi

_MAKE_ARGS=(
  "libssh.a"
  "openbsd-compat/libopenbsd-compat.a"
)

case "${_3PP_PLATFORM}" in
  mac-*)
    _MAKE_ARGS=( "-j" "$(sysctl -n hw.logicalcpu)" "${_MAKE_ARGS[@]}" )
    ;;
  linux-*)
    _CONFIG_ARGS=( "--without-zlib" "${_CONFIG_ARGS[@]}" "LIBS=-lpthread" )
    _MAKE_ARGS=( "-j" "$(nproc)" "${_MAKE_ARGS[@]}" )
    ;;
esac

./configure "${_CONFIG_ARGS[@]}" || cat config.log

make "${_MAKE_ARGS[@]}"

# OpenSSH does not export *.a and *.h files with a make install. So we have to
# copy them instead.

mkdir -p "${PREFIX}/lib"
cp libssh.a "${PREFIX}/lib/"
cp openbsd-compat/libopenbsd-compat.a "${PREFIX}/lib/"

mkdir -p "${PREFIX}/include/openssh/openbsd-compat"
cp -r *.h "${PREFIX}/include/openssh/"
cp -r openbsd-compat/*.h "${PREFIX}/include/openssh/openbsd-compat/"
