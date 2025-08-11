#!/bin/bash
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

mkdir -p "${PREFIX}/build-support"
cp raw_source_0.pem "${PREFIX}/cacert.pem"
cp "$(dirname $0)/setup-hook.py" "${PREFIX}/build-support/setup-hook.py"