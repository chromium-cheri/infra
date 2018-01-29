# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from services.flake_failure import pass_rate_util
from waterfall.flake import flake_constants
from waterfall.test import wf_testcase


class PassRateUtilTest(wf_testcase.WaterfallTestCase):

  def testArePassRatesConverged(self):
    self.assertFalse(
        pass_rate_util.ArePassRatesConverged(0, None, 25, 50, margin=0.01))
    self.assertTrue(
        pass_rate_util.ArePassRatesConverged(0.5, 100, 25, 50, margin=0.01))
    self.assertFalse(
        pass_rate_util.ArePassRatesConverged(0.5, 100, 50, 50, margin=0.01))
    self.assertTrue(
        pass_rate_util.ArePassRatesConverged(0.5, 100, 50, 50, margin=0.5))

  def testTestDoesNotExist(self):
    self.assertTrue(
        pass_rate_util.TestDoesNotExist(
            flake_constants.PASS_RATE_TEST_NOT_FOUND))
    self.assertFalse(pass_rate_util.TestDoesNotExist(0))
    self.assertFalse(pass_rate_util.TestDoesNotExist(1.0))
    self.assertFalse(pass_rate_util.TestDoesNotExist(0.5))
    self.assertFalse(pass_rate_util.TestDoesNotExist(None))
