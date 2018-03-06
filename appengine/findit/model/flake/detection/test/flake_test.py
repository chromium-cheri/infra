# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime
import mock

from gae_libs.testcase import TestCase

from model.flake.detection.flake_issue import FlakeIssue


class FlakeTest(TestCase):

  def testCreate(self):
    step_name = 'step'
    test_name = 'test'
    project_id = 'chromium'

    flake = Create(step_name, test_name, project_id=project_id)
    self.assertEqual(step_name, flake.step_name)
    self.assertEqual(test_name, flake.test_name)
    self.assertEqual(project_id, flake.project_id)
    self.assertEqual('{}/{}'.format(step_name, test_name), flake.key.id)