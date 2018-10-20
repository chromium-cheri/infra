#!/bin/bash
# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

mingw_dir=mingw32
if [[ -d mingw64 ]]; then
  mingw_dir=mingw64
fi

./cmd/git.exe config -f $mingw_dir/etc/gitconfig core.autocrlf     false
./cmd/git.exe config -f $mingw_dir/etc/gitconfig core.filemode     false
./cmd/git.exe config -f $mingw_dir/etc/gitconfig core.preloadindex true
./cmd/git.exe config -f $mingw_dir/etc/gitconfig core.fscache      true

SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" >/dev/null && pwd )"
cp $SCRIPT_DIR/profile.d.python.sh etc/profile.d/python.sh
cp $SCRIPT_DIR/profile.d.vpython.sh etc/profile.d/vpython.sh

rmdir $PREFIX

unpack_dir=`cwd`
cd ..
mv $unpack_dir $PREFIX
