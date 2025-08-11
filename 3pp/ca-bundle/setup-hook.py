#!/usr/bin/env python3
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

def setup(exe):
  import pathlib

  def pre_configure(exe) -> bool:
    exe.env['GIT_SSL_CAINFO'] = str(
        pathlib.Path(exe.env['ca_bundle'], 'cacert.pem'))
    return True

  exe.add_hook('preConfigure', pre_configure)
  pass


setup(exe)
