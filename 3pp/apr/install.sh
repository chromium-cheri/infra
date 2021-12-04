#!/bin/bash
# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e

PREFIX="$1"

CFLAGS="-Wno-format -Wno-implicit-function-declaration" ./configure --prefix="$PREFIX"
make install "-j$(nproc)"
