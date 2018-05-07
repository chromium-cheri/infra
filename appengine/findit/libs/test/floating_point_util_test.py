# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from libs import floating_point_util
from waterfall.test import wf_testcase


class FloatingPointUtilTest(wf_testcase.WaterfallTestCase):

  def testIsAutorevertEnabled(self):
    self.assertTrue(floating_point_util.Equals(1.0, 1.0))
    self.assertTrue(floating_point_util.Equals(0, 0))
    self.assertTrue(floating_point_util.Equals(-1, -1))
    self.assertTrue(floating_point_util.Equals(0.9999999999, 1.0))
    self.assertFalse(floating_point_util.Equals(0.999, 1.0))
