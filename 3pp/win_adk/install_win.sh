#!/bin/bash
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

ls -la .
head ./raw_source_0.exe
./raw_source_0 '/quiet' '/layout' extracted
ls -la .
ls "$PREFIX"