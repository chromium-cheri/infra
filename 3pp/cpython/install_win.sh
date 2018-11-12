#!/bin/bash
# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

lessmsi x python*.msi
rm -rf SourceDir/Windows
rm -rf SourceDir/tcl
rm -rf SourceDir/Doc
rm -rf SourceDir/DLLs/tcl*.*
rm -rf SourceDir/DLLs/tk*.*
rm -rf SourceDir/include
rm -rf SourceDir/libs
rm -rf SourceDir/Lib/test
rm -rf SourceDir/Lib/tkinter
rm -rf SourceDir/Tools/Scripts

mv SourceDir/* "$PREFIX"

"$PREFIX/python.exe" $(where pip_bootstrap.py) "$PREFIX"

