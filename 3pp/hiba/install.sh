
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
PROCS="$(nproc)"
PTHREAD="-lpthread"
case $_3PP_PLATFORM in
  mac-amd64)
    TARGET=darwin64-x86_64-cc
    ;;
  mac-arm64)
    TARGET=darwin64-arm64-cc
    ;;
  linux-armv6l)
    TARGET=linux-armv4
    ;;
  linux-*)
    TARGET="linux-${CROSS_TRIPLE%%-*}"
    ;;
  *)
    echo IDKWTF
    exit 1
    ;;
esac
# OPENSSL
git clone 'https://github.com/openssl/openssl.git'
pushd 'openssl'
# Get latest tagged release
git checkout \
    "tags/$(git tag | grep -E '^openssl-[0-9]+\.[0-9]+\.[0-9]+$' | tail -n1)"
mkdir 'ssl_out'
SSL_DIR="$(pwd)/ssl_out"
SSL_BIN_DIR="${SSL_DIR}/bin"
perl Configure $PTHREAD --prefix="$SSL_DIR" --cross-compile-prefix= \
  no-shared "$TARGET"
make -j "$PROCS"
make install_sw
popd
find "${SSL_DIR}" -type f >&2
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
find "${OPENSSH_DIR}" -type f >&2
popd
# HIBA
ls -l
tag="$(git tag | tail -n1)"
git checkout "tags/$tag" -b "$tag"
mkdir m4
# autoreconf --install --force
./autogen.sh
bash -x ./configure \
    --prefix="$PREFIX" \
    --with-opensshdir="$OPENSSH_DIR" \
    --with-openssldir="${SSL_DIR}/include/openssl"
make -j"$PROCS"
make install
find "$PREFIX" -type f
