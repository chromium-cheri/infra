#!/bin/bash
# Copyright 2022 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"
BINARY_LOC=~/cr/infra_internal/infra_internal/tools/purple_panda/PurplePanda/Build/Debug/Purple_Panda-Swift.app

# Build the Scheme
cd ~/cr/infra_internal/infra_internal/tools/purple_panda/PurplePanda
xcodebuild -scheme Purple_Panda-Swift build
# Copy the binary
cp -r $BINARY_LOC $PREFIX/purple_panda