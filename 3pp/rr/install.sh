#!/bin/bash
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

sudo apt-get -y install ccache g++-multilib gdb pkg-config\
  python3-pexpect manpages-dev capnproto libcapnp-dev

pwd
ls
cd ..
ls
cd out
ls
cmake -DCMAKE_BUILD_TYPE=Release ../checkout

make -j8
sudo make install