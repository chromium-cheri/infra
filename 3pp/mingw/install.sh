#!/bin/bash
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

PREFIX="$1"

mkdir -p "${PREFIX}"/bin
cp mingw64/bin/gcc.exe "${PREFIX}"/bin
cp mingw64/bin/sed.exe "${PREFIX}"/bin
cp usr/bin/bison.exe "${PREFIX}"/bin
