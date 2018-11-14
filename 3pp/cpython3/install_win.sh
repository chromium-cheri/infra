#!/bin/bash
# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

# Remove all .msi bits we don't want.
rm -vrf *_d.msi *_pdb.msi test.msi tcl*.msi doc.msi dev.msi launcher.msi \
  path.msi pip.msi tools.msi

# Extract the rest of the msi's to the current directory.
for x in *.msi; do
  lessmsi x $x $(cygpath -w $(pwd))"\\"
done

# Move the meat where we actually want it.
mkdir "$PREFIX/bin"
mv SourceDir/* "$PREFIX/bin"

# Install pip_bootstrap things.
"$PREFIX/bin/python.exe" $(where pip_bootstrap.py) "$PREFIX/bin"
