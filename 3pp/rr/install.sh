#!/bin/bash
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

sudo apt-get -y install ccache g++-multilib gdb \
  python3-pexpect manpages-dev \
  capnproto libcapnp-dev

mkdir obj && cd obj
cmake -DCMAKE_BUILD_TYPE=Release ..

make -j8
sudo make install
