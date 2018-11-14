#!/bin/bash
# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

# The commandline for lessmsi is a bit weird. We MUST provide an absolute
# windows path which ends with slash in order for it to extract to our present
# location. Otherwise it will assume we're passing it a path of a file in the
# msi archive that we want to extract.
lessmsi x install.msi $(cygpath -w $(pwd))"\\"

rm -vrf SourceDir/Windows
rm -vrf SourceDir/tcl
rm -vrf SourceDir/Doc
rm -vrf SourceDir/DLLs/tcl*.*
rm -vrf SourceDir/DLLs/tk*.*
rm -vrf SourceDir/include
rm -vrf SourceDir/libs
rm -vrf SourceDir/Lib/test
rm -vrf SourceDir/Lib/tkinter
rm -vrf SourceDir/Tools/Scripts

mkdir "$PREFIX/bin"
mv SourceDir/* "$PREFIX/bin"

"$PREFIX/bin/python.exe" $(where pip_bootstrap.py) "$PREFIX/bin"
