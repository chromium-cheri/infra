#!/bin/bash
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e # Exit immediately if a command exits with a non-zero status.
set -x # Print commands and their arguments as they are executed.
set -o pipefail

# hiba depends on openssh
# openssh depends on openssl

# build
# 1) openssl
# 2) openssh
# 3) hiba

PREFIX="$1"
DEPS="$2"

PROCS="$(nprocs 2>/dev/null)"
if [[ -z "$PROCS" ]]; then
  PROCS=1
fi

# OPENSSL
git clone 'https://github.com/openssl/openssl.git'
pushd 'openssl'
mkdir 'ssl'
SSL_DIR="$(readlink -f 'ssl')"
SSL_BIN_DIR="${SSL_DIR}/bin"
./Configure --prefix="$SSL_DIR" -–openssldir="$SSL_DIR" -Wl -–enable-new-dtags
make -j"$PROCS" install_sw
make install
popd

# OPENSSH
git clone 'https://github.com/openssh/openssh-portable.git'
pushd 'openssh-portable'
mkdir 'openssh'
OPENSSH_DIR="$(readlink -f 'openssh')"
autoreconf
PATH="${SSL_BIN_DIR}:${PATH}"
./configure --with-ssl-dir="${SSL_DIR}" --prefix="$OPENSSH_DIR" >&2
make -j"$PROCS"
make install
popd

# HIBA
./autogen.sh
./configure --prefix="$PREFIX"
make -j"$PROCS"
make install
