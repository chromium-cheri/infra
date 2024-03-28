#!/bin/bash
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e # Exit immediately if a command exits with a non-zero status.
set -x # Print commands and their arguments as they are executed.
set -o pipefail

PREFIX="$1"
# DEPS_PREFIX="$2"

ls -l

# For 1.35 specifically, iconv is detected druing configure, but -liconv is
# missing from LDFLAGS.
#
# See https://github.com/Homebrew/homebrew-core/blob/93a0fab0d680b1961526a46c2622e6d0056b22f5/Formula/g/gnu-tar.rb#L46-L50
# See https://savannah.gnu.org/bugs/?64441
# See http://git.savannah.gnu.org/cgit/tar.git/commit/?id=8632df39
# 
if [[ "${_3PP_VERSION}" == "1.35" ]]; then
  export LDFLAGS="-liconv"
fi

./bootstrap
./configure --prefix="${PREFIX}" || cat config.log
make -j $(nproc) install
