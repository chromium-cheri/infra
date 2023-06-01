#!/bin/bash
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

nmake -f makefile.msc

mkdir "${PREFIX}/bin"
cp *.exe "${PREFIX}/bin"

mkdir "${PREFIX}/include"
cp bzlib.h "${PREFIX}/include"

mkdir "${PREFIX}/lib"
cp *.lib "${PREFIX}/lib"
