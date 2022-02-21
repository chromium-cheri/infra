#!/bin/bash
# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

. $(dirname $0)/cross_util.sh

export HOSTCC=$(3pp_toggle_host; echo $CC)
./configure --prefix="${PREFIX}" --host="${CROSS_TRIPLE}"
make -j $(nproc)
make install
