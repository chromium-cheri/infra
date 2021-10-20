# Copyright (c) 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import unittest


class TestDevtoolsFrontendServer(unittest.TestCase):
  def testWillFail(self):
    self.assertEqual(5, 9)


if __name__ == '__main__':
  unittest.main()        