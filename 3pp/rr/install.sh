#!/bin/bash
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

#sudo apt-get install ccache
#sudo apt-get install ccache g++-multilib \
#  python3-pexpect manpages-dev \
#  capnproto libcapnp-dev

mkdir obj && cd obj
cmake -DCMAKE_BUILD_TYPE=Release ..

CC=clang CXX=clang++ cmake -G Ninja -DCMAKE_BUILD_TYPE=Release ..
cmake --build .
sudo cmake --build . --target install
#make -j8
#sudo make install
