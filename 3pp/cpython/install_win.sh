#!/bin/bash
# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

# by default bash on windows seems to have globbing turned off, so make sure to
# turn it on.
set +f

PREFIX="$1"

lessmsi x install.msi

rm -rf SourceDir\\Windows
rm -rf SourceDir\\tcl
rm -rf SourceDir\\Doc
rm -rf SourceDir\\DLLs\\tcl*.*
rm -rf SourceDir\\DLLs\\tk*.*
rm -rf SourceDir\\include
rm -rf SourceDir\\libs
rm -rf SourceDir\\Lib\\test
rm -rf SourceDir\\Lib\\tkinter
rm -rf SourceDir\\Tools\\Scripts

mv SourceDir\\* "$PREFIX"

"$PREFIX\\python.exe" $(where pip_bootstrap.py) "$PREFIX"
# This is full of .exe shims which don't work correctly unless you put
# python.exe on %PATH% (via a hack in pip_bootstrap.py). Currently (2018/11/12)
# we don't put python.exe on %PATH% for devs, and we don't use these shims on
# bots.
#
# Rather than have a folder full of maybe-broken exes, we remove them here.
rm -rf "$PREFIX\\Scripts"
