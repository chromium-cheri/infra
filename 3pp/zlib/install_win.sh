#!/bin/bash
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

# PATH=$(echo $PATH | sed 's/:\/usr\/bin//g'):/usr/bin

ls -l

nmake -f win32/Makefile.msc zlib.lib

ls -l

mkdir -p "${PREFIX}/lib"
mkdir -p "${PREFIX}/include"
cp zlib.h "${PREFIX}/include/"
cp zlib.lib  "${PREFIX}/lib/"

ls -lR ${PREFIX}
