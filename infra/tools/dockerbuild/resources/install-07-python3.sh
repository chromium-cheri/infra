#!/bin/bash
# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

# Build host Python3 installation. It is installed as an "alternate"
# Python interpreter, that is, it must be called as "python3".
#
# This script consumes:
# - ARCHIVE_PATH is the path to the Python archive file.
#
# This script expects to be called in a host build environment.

# Load our installation utility functions.
. /install-util.sh

if \
  [ -z "${ARCHIVE_PATH}" ] || \
  [ -z "${CROSS_CONFIG_SITE}" ]; then
  echo "ERROR: Missing required environment."
  exit 1
fi

# Resolve CROSS_CONFIG_SITE to absolute path, since we will reference it after
# we chdir.
CROSS_CONFIG_SITE=$(abspath ${CROSS_CONFIG_SITE})

# Unpack our archive and enter its base directory (whatever it is named).
tar -xzf "${ARCHIVE_PATH}"
cd "$(get_archive_dir "${ARCHIVE_PATH}")" || exit 1

##
# Build Host Python3
##

toggle_host

./configure \
  --prefix="${LOCAL_PREFIX}"
make -j"$(nproc)"
make install

##
# Build Cross-compile Python3
##
toggle_cross

# (Cross) We preserve the host's "pybuilddir.txt" because of a bug in Python's
# cross-compile code. Currently, that file points to local (builder) versions
# of compiled Python libraries from the previous compile. During the
# cross-compile build, it will point to the cross-compile subdirectory instead.
# Then, when Python tries to actually run its own scripts, it will use the
# cross-compile directory for its PYTHONPATH instead of the builder directory
# (see Makefile).
#cp pybuilddir.txt host-pybuilddir.txt
make clean

CONFIG_SITE=${CROSS_CONFIG_SITE} READELF=`which readelf` \
  ./configure \
  --prefix="${CROSS_PREFIX}" \
  --host=${CROSS_TRIPLE} \
  --build=$(gcc -dumpmachine) \
  --disable-ipv6
make -j$(nproc)

# Restore "pybuilddir.txt" and build for installation. Since this invalidates
# some of the built artifacts, but we can't "make install" with multiple jobs,
# re-run "make" first as an optimization.
#cp host-pybuilddir.txt pybuilddir.txt
#make -j$(nproc)
make install
