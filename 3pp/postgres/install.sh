#!/bin/bash
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

die() {
        printf '%s\n' "$@" 1>&2
        exit 1
}

set -e
set -x
set -o pipefail

PREFIX="$1"

test -n "$1" || die 'need prefix $1'

./configure --prefix="$PREFIX" --host="$CROSS_TRIPLE" CC=gcc CFLAGS=-static LDFLAGS=-static
make -j "$(nproc)"
make install
