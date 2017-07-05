#!/bin/bash
# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

# Install cross-compiled "libffi".
#
# This script consumes:
# - ARCHIVE_PATH is the path to the Perl archive file.

set -e
set -x
set -o pipefail

# Load our installation utility functions.
. ${SETUP_ROOT}/install-util.sh

if [ -z "${ARCHIVE_PATH}" ]; then
  echo "ERROR: Missing required environment."
  exit 1
fi

ROOT=${PWD}

# Unpack our archive and enter its base directory (whatever it is named).
tar -xzf ${ARCHIVE_PATH}
cd $(get_archive_dir ${ARCHIVE_PATH})

./configure \
  --prefix="${CROSS_PREFIX}" \
  --host="${CROSS_TRIPLE}"
make -j$(nproc)
make install
