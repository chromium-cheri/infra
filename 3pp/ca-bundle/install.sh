#!/bin/bash
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

cp raw_source_0.pem "${out}/cacert.pem"

mkdir "${out}/build-support"
cat > "${out}/build-support/setup-hook.py" << EOF
def setup(exe):
  import pathlib

  def pre_configure(exe) -> bool:
    exe.env['CURL_CA_BUNDLE'] = str(pathlib.Path(exe.env['ca_bundle'], 'cacert.pem'))
    return True

  exe.add_hook('preConfigure', pre_configure)

setup(exe)
EOF
