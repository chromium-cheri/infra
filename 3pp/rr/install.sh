#!/bin/bash
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

sudo apt-get -y install ccache:arm64 g++-multilib:arm64 gdb:arm64 \
  python3-pexpect:arm64 manpages-dev:arm64 capnproto:arm64 libcapnp-dev:arm64

pwd
ls
cd ..
ls
cd out
ls
cmake -DCMAKE_BUILD_TYPE=Release ../checkout

make -j8
sudo make install