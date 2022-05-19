#!/bin/bash
# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

./configure.py --bootstrap

python --version
python3 --version

# Replace cl with clang-cl
get-content build.ninja | %{$_ -replace "cxx = cl","cxx = C:\src\chromium\src\third_party\llvm-build\Release+Asserts\bin\clang-cl.exe"} | set-content build.ninja.tmp
get-content build.ninja.tmp | set-content build.ninja
# Remove /GL to avoid unused command line argument
get-content build.ninja | %{$_ -replace "/GL",""} | set-content build.ninja.tmp
get-content build.ninja.tmp | set-content build.ninja

./ninja all
./ninja_test
if [[ $_3PP_PLATFORM == windows* ]]; then
  cp ninja.exe "$PREFIX"
else
  cp ninja "$PREFIX"
fi
