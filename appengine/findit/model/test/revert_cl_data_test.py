# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import unittest

from model.revert_cl_data import RevertCLData


class RevertCLDataTest(unittest.TestCase):
  def testGetCLURL(self):
    url = 'https://codereview.chromium.org/12345'
    cl = RevertCLData.Create(url)
    self.assertEqual(url, cl.revert_cl_url)
