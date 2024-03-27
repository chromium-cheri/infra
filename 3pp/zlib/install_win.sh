#!/bin/bash
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

PATH=$(echo $PATH | sed 's/:\/usr\/bin//g'):/usr/bin

ls -l

if [[ $_3PP_PLATFORM == $_3PP_TOOL_PLATFORM ]]; then # not cross-compiling
  nmake -f win32/Makefile.msc test
fi
nmake -f win32/Makefile.msc

ls -l
