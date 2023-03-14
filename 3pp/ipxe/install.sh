#!/bin/bash
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e # Exit immediately if a command exits with a non-zero status.
set -x # Print commands and their arguments as they are executed.
set -o pipefail

log() {
  printf '%s\n' "$@" >&2
}

PREFIX="$1"
log pwd: $pwd
CONFIG="$(pwd)/src/config"
log config path: $CONFIG

log general.h:
find . -type f -name general.h | while read line; do log $line; done
# enable https
sed -i 's/^.*DOWNLOAD_PROTO_HTTPS.*$/#define DOWNLOAD_PROTO_HTTPS/' \
    "${CONFIG}/general.h"
grep 'DOWNLOAD_PROTO_HTTPS' "${CONFIG}/general.h" | \
    while read line; do log $line; done

# enable framebuffer
sed -i 's/^.*CONSOLE_FRAMEBUFFER.*$/#define CONSOLE_FRAMEBUFFER/' \
    "${CONFIG}/console.h"
grep 'CONSOLE_FRAMEBUFFER' "${CONFIG}/console.h" | \
    while read line; do log $line; done

# Build ipxe
cd src
make bin-x86_64-efi/ipxe.efi | while read line; do log $line; done
cp bin-x86_64-efi/ipxe.efi "$PREFIX"
