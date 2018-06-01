# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from gae_libs.testcase import TestCase
from model.flake.detection.flake import Flake
from model.flake.detection.flake import NormalizeTestName


class FlakeTest(TestCase):

  def testNormalizeTestNameValueParameter(self):
    test_name = 'A/ColorSpaceTest.testNullTransform/1'
    self.assertEqual('ColorSpaceTest.testNullTransform',
                     NormalizeTestName(test_name))

  def testNormalizeTestNameTypeParameter(self):
    test_name = '1/GLES2DecoderPassthroughFixedCommandTest/4.InvalidCommand'
    self.assertEqual('GLES2DecoderPassthroughFixedCommandTest.InvalidCommand',
                     NormalizeTestName(test_name))

  def testNormalizeTestNameNonOp(self):
    gtest_name = 'AMPPageLoadMetricsObserverTest.NonAMPPage'
    self.assertEqual(gtest_name, NormalizeTestName(gtest_name))
    webkit_layout_test_name = 'webaudio/internals/scriptprocessornode-detached-no-crash.html  '
    self.assertEqual(webkit_layout_test_name,
                     NormalizeTestName(webkit_layout_test_name))

  def testGetId(self):
    project = 'chromium'
    step_name = 'step'
    test_name = 'test'
    self.assertEqual('chromium/step/test',
                     Flake.GetId(project, step_name, test_name))

  def testGet(self):
    project = 'chromium'
    step_name = 'step'
    test_type = 'type'
    test_name = 'test'
    normalized_test_name = 'normalized_test'

    flake_id = 'chromium/step/test'
    flake = Flake(
        project=project,
        step_name=step_name,
        test_name=test_name,
        test_type=test_type,
        normalized_test_name=normalized_test_name,
        id=flake_id)
    flake.put()
    self.assertEqual(flake, Flake.Get(project, step_name, test_name))

  def testCreate(self):
    project = 'chromium'
    step_name = 'step'
    test_type = 'type'
    test_name = 'instance/suite.PRE_PRE_test/1'

    flake = Flake.Create(project, step_name, test_name, test_type)
    flake.put()

    flakes = Flake.query(Flake.project == project, Flake.step_name == step_name,
                         Flake.test_name == test_name).fetch()
    self.assertEqual(1, len(flakes))
    self.assertEqual(flake, flakes[0])
    self.assertEqual('suite.test', flakes[0].normalized_test_name)
