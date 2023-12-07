#!/bin/bash
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

cd "govc"

PREFIX="$1"
PKGPATH='github.com/vmware/govmomi/govc/flags'
COMMIT="$(git rev-parse HEAD)"
BUILD_DATE="$(date -u)"

go build -ldflags="-X '${PKGPATH}.BuildVersion=${_3PP_VERSION}'
                   -X '${PKGPATH}.BuildCommit=${COMMIT}'
                   -X '${PKGPATH}.BuildDate=${BUILD_DATE}'" -o "$PREFIX"
