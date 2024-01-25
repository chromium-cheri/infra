#!/bin/bash
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

sudo apt-get -y install ccache cmake make g++-multilib gdb \
  python3-pexpect manpages-dev capnproto libcapnp-dev

pwd
ls
cd ../out
pwd
ls
cmake -DCMAKE_BUILD_TYPE=Release ../checkout

#CC=clang CXX=clang++ cmake -G Ninja -DCMAKE_BUILD_TYPE=Release ../checkout
#cmake --build .
#sudo cmake --build . --target install

make -j8
sudo make install