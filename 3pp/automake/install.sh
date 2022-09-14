#!/bin/bash
# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

./configure --enable-static --disable-shared \
  --prefix "$PREFIX" \
  --host "$CROSS_TRIPLE"
make install -j $(nproc)

mkdir -p "$PREFIX/build-support"
cat > "$PREFIX/build-support/setup-hook.py" << EOF
def setup(exe):
  import os

  def activate_pkg(exe) -> bool:
    ctx = exe.current_context
    if (aclocal := ctx.pkg.joinpath('share', 'aclocal')).is_dir():
      print(aclocal)
      if path := exe.env.get('ACLOCAL_PATH'):
        exe.env['ACLOCAL_PATH'] = os.path.pathsep.join([path, str(aclocal)])
      else:
        exe.env['ACLOCAL_PATH'] = str(aclocal)
    return True

  exe.add_hook('activatePkg', activate_pkg)
  pass

setup(exe)
EOF
