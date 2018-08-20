# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json
import os
from StringIO import StringIO
import unittest

import mock

from util_scripts.experiments import single_run_experiment


class SingleRunExperimentTest(unittest.TestCase):

  def testParseSwarmingCommandResult(self):
    self.assertEqual(
        'abcdef000000',
        single_run_experiment.ParseSwarmingCommandResult('\n'.join([
            'ignore',
            '\t  swarming.py collect http://swarming.url abcdef000000  ',
            'ignore'
        ])))
    with self.assertRaises(single_run_experiment.NoSwarmingTaskIdException):
      single_run_experiment.ParseSwarmingCommandResult(
          '\nsome error occurred\n\n')

  def testComposeSwarmingTaskTriggerCommand(self):
    os.environ['SWARMING_PY'] = 'not_real.py'
    expected = [
        'python', 'not_real.py', 'trigger', '-I', 'isolateserver.appspot.com',
        '-S', 'chromium-swarm.appspot.com', '-d', 'os', 'Mac', '-d', 'pool',
        'findit', '-s', '600dbeefbadd0beef0', '--', '--gtest_count=1'
    ]
    self.assertEqual(
        expected,
        single_run_experiment.ComposeSwarmingTaskTriggerCommand(
            'os:Mac,pool:findit', '600dbeefbadd0beef0', 1, '--gtest_count=%d'))

  @mock.patch('__builtin__.open')
  def testMainBadExperiment(self, mock_open):
    mock_open.return_value = StringIO(json.dumps({}))
    with self.assertRaises(AssertionError):
      single_run_experiment.main('some_path.json')
