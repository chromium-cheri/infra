#!/bin/bash
# Copyright 2022 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e # Exit immediately if a command exits with a non-zero status.
set -x # Print commands and their arguments as they are executed.
set -o pipefail

PREFIX="$1"
DEPS="$2"

python3.8 --version
python3.8 ${DEPS}/meson.py setup ${PREFIX}
python3.8 ${DEPS}/meson.py compile -C ${PREFIX}
python3.8 ${DEPS}/meson.py install -C ${PREFIX}

