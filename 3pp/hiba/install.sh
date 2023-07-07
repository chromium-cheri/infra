#!/bin/bash
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e # Exit immediately if a command exits with a non-zero status.
set -x # Print commands and their arguments as they are executed.
set -o pipefail

# hiba depends on the binaries and source of openssh.
# openssh depends on openssl or libressl.

PREFIX="$1"
DEPS="$2"

git clone 'https://github.com/libressl/portable.git' libressl
mkdir libressl/out
git clone 'https://github.com/openssh/openssh-portable.git' openssh

pushd libressl
libre_include="$(pwd)/out"
./autogen.sh
./configure --prefix="$(readlink -f out)"
make
make install
popd

pushd openssh
autoreconf
./configure --with-ssl-dir="${libre_include}" >&2
make
popd

./configure --prefix "$PREFIX" --with-opensshdir=openssh
make
make install
