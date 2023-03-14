#!/bin/bash
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e # Exit immediately if a command exits with a non-zero status.
set -x # Print commands and their arguments as they are executed.
set -o pipefail

PREFIX="$1"
CONFIG="$(pwd)/src/config"

enable_config=(
  NET_PROTO_LLDP
  DOWNLOAD_PROTO_HTTPS
  CONSOLE_FRAMEBUFFER
)
enable_console=(
    CONSOLE_FRAMEBUFFER
)

for setting in "${enable_config[@]}"; do
  sed -i "s/^.*${setting}.*$/#define ${setting}/" \
      "${CONFIG}/general.h"
done

# enable framebuffer
for setting in "${enable_console[@]}"; do
  sed -i "s/^.*${setting}.*$/#define ${setting}/" \
      "${CONFIG}/console.h"
done

cd src
make bin-x86_64-efi/ipxe.efi | while read line; do log $line; done
cp bin-x86_64-efi/ipxe.efi "$PREFIX"
