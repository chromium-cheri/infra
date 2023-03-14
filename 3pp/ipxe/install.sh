#!/bin/bash
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e # Exit immediately if a command exits with a non-zero status.
set -x # Print commands and their arguments as they are executed.
set -o pipefail

PREFIX="$1"
echo pwd: $pwd
CONFIG="$(pwd)/src/config"
echo config path: $CONFIG
echo files
find .
# enable HTTPS
echo general.h:
find . -type f -name general.h
sed -i 's/^.*DOWNLOAD_PROTO_HTTPS.*$/#define DOWNLOAD_PROTO_HTTPS/' \
    "${CONFIG}/general.h"
sed -i 's/^.*CONSOLE_FRAMEBUFFER.*$/#define CONSOLE_FRAMEBUFFER/' \
    "${CONFIG}/console.h"

# Build ipxe
cd src
make bin-x86_64-efi/ipxe.efi
cp bin-x86_64-efi/ipxe.efi "$PREFIX"
