#!/bin/bash
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e # Exit immediately if a command exits with a non-zero status.
set -x # Print commands and their arguments as they are executed.
set -o pipefail

# set +e # Exit immediately if a command exits with a non-zero status.
# set -x # Print commands and their arguments as they are executed.
# set +o pipefail

# hiba depends on openssh
# openssh depends on openssl

# build
# 1) openssl
# 2) openssh
# 3) hiba

PREFIX="$1"
DEPS="$2"

PROCS="$(nproc)"

# OPENSSL
git clone 'https://github.com/openssl/openssl.git'
pushd 'openssl'
mkdir 'ssl_out'
SSL_DIR="$(pwd)/ssl_out"
SSL_BIN_DIR="${SSL_DIR}/bin"
git checkout \
    "tags/$(git tag | grep -E '^openssl-[0-9]+\.[0-9]+\.[0-9]+$' | tail -n1)"
./Configure --prefix="$SSL_DIR" --openssldir="$SSL_DIR"
# make -j"$PROCS" install_sw
make install_sw
make install
popd

# OPENSSH
git clone 'https://github.com/openssh/openssh-portable.git'
pushd 'openssh-portable'
mkdir 'openssh'
OPENSSH_DIR="$(pwd)/openssh"
PATH="${SSL_BIN_DIR}:${PATH}"
tag="$(git describe --tags "$(git rev-list --tags --max-count=1)")"
git checkout "tags/$(git tag | tail -n1)"
autoreconf
./configure --with-ssl-dir="$SSL_DIR" --prefix="$OPENSSH_DIR" >&2
make -j"$PROCS"
make install
popd

# HIBA
./autogen
autoreconf
./configure --prefix="$PREFIX"
make -j"$PROCS"
make install
