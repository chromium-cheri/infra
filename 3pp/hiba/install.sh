#!/bin/bash
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

# set -e # Exit immediately if a command exits with a non-zero status.
# set -x # Print commands and their arguments as they are executed.
# set -o pipefail

set +e # Exit immediately if a command exits with a non-zero status.
set -x # Print commands and their arguments as they are executed.
set +o pipefail

# hiba depends on the binaries and source of openssh.
# openssh depends on openssl or libressl.

PREFIX="$1"
DEPS="$2"

# git clone 'https://github.com/libressl/portable.git' libressl
# mkdir libressl/out
# git clone 'https://github.com/openssh/openssh-portable.git' openssh

# pushd libressl
# libre_include="$(pwd)/out"
# ./autogen.sh
# ./configure --prefix="$(readlink -f out)"
# make
# make install
# popd

git clone "https://github.com/openssh/openssh-portable.git"

pushd .
cd openssh-portable
autoreconf
ln -s "${DEPS}/include/openssl" "${DEPS}/include/openssl/include"
ln -s "${DEPS}/include/openssl" "${DEPS}/include/openssl/lib"
ln -s "${DEPS}/include/openssl" "${DEPS}/include/openssl/lib64"
ln -s "${DEPS}/bin" "${DEPS}/include/openssl/apps"
# printf 'find openssl in deps\n' >&2
#find "${DEPS}" -type f -name openssl >&2
PATH="${DEPS}/bin:${PATH}"
find / -type f -name 'libcrypto.so*' >&2
openssl_bin="${DEPS}/bin/openssl" \
  ./configure \
    --with-ssl-dir="${DEPS}/include/openssl" \
    -with-libs=-lpthread \
    >&2
exit_code=$?
printf 'config.log:\n' >&2
cat -n config.log
printf 'configure script:\n' >&2
cat -n configure
if [[ "$exit_code" != 0 ]]; then
  exit "$exit_code"
fi
make
popd
./configure --prefix "$PREFIX" --with-opensshdir=openssh-portable
make
make install

