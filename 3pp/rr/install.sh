#!/bin/bash
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

sudo apt-get -y install ccache g++-multilib # \
  #python3-pexpect manpages-dev \
  #capnproto libcapnp-dev

PROTOC_OPT=
if [[ $_3PP_PLATFORM != $_3PP_TOOL_PLATFORM ]]; then  # cross compiling
  BUILD_PROTOC=`which protoc`
  PROTOC_OPT=-DWITH_PROTOC=${BUILD_PROTOC}
fi

mkdir obj && cd obj
cmake -DCMAKE_BUILD_TYPE=Release ..
#cmake .. \
#  -DCMAKE_BUILD_TYPE:STRING=Release \
#  -DCMAKE_INSTALL_PREFIX:STRING="${PREFIX}" \
#  -DCMAKE_CXX_STANDARD=14 \
#  ${PROTOC_OPT}

make -j8
sudo make install
