# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import setuptools

setuptools.setup(
  name='dataflow',
  version='0.0.1',
  package_dir={'dataflow': ''},
  packages=['dataflow', 'dataflow.common'],
)
