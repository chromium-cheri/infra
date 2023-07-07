#!/bin/bash
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e # Exit immediately if a command exits with a non-zero status.
set -x # Print commands and their arguments as they are executed.
set -o pipefail

PREFIX="$1"

git clone "https://github.com/openssh/openssh-portable.git"
printf 'openssl debug' >&2
find / -type f -name 'opensslv.h' 1>&2 | sed 's/^/  | /'
printf '  +---------------\ncomplete\n' >&2
pushd .
cd openssh-portable
autoreconf
./configure
make
popd
./configure --prefix "$PREFIX" --with-opensshdir=openssh-portable
make
make install
