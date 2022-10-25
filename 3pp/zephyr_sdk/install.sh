#!/bin/bash
# Copyright 2022 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PACKAGE_NAME="$1"

#cd $PACKAGE_NAME
ls
./setup.sh

