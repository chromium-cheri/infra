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


case $_3PP_PLATFORM in
  windows-*)
    PTHREAD=""
    PERL="perl.bat"
    # Move /usr/bin to the end of PATH because otherwise nmake will use
    # /usr/bin/link, which doesn't work, instead of the MSVC linker.
    PATH=$(echo $PATH | sed 's/:\/usr\/bin//g'):/usr/bin
    ;;
  *)
    PROCS="$(nproc)"
    PTHREAD="-lpthread"
    PERL="perl"
    ;;
esac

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
  windows-amd64)
    TARGET="VC-WIN64A"
    ;;
  windows-386)
    TARGET="VC-WIN32"
    ;;
  windows-arm64)
    TARGET="VC-WIN64-ARM"
    ;;
  *)
    echo IDKWTF
    exit 1
    ;;
esac

# OPENSSL
git clone 'https://github.com/openssl/openssl.git'
pushd 'openssl'

git checkout \
    "tags/$(git tag | grep -E '^openssl-[0-9]+\.[0-9]+\.[0-9]+$' | tail -n1)"

mkdir 'ssl_out'
SSL_DIR="$(pwd)/ssl_out"
SSL_BIN_DIR="${SSL_DIR}/bin"

echo PATH=$PATH
${PERL} Configure $PTHREAD --prefix="$SSL_DIR" --cross-compile-prefix= \
  no-shared $ARGS "$TARGET"

case $_3PP_PLATFORM in
  windows-*)
    nmake
    if [[ $_3PP_PLATFORM == $_3PP_TOOL_PLATFORM ]]; then # not cross-compiling
      nmake test
    fi
    nmake install_sw
    ;;
  *)
    make -j "$PROCS"
    if [[ $_3PP_PLATFORM == $_3PP_TOOL_PLATFORM ]]; then # not cross-compiling
      make test
    fi
    make install_sw
    ;;
esac
# ./Configure --prefix="$SSL_DIR" --openssldir="$SSL_DIR"
# # make -j"$PROCS" install_sw
# make install_sw
# make install
popd

find "${SSL_DIR}" -type f >&2
exit 0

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
