# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock

from google.appengine.ext import deferred

from libs import time_util
from model.flake.detection.flake import Flake
from model.flake.detection.flake_occurrence import FlakeOccurrence
from model.flake.detection.flake_occurrence import FlakeType
from model.flake.detection.flake_issue import FlakeIssue
from services import bigquery_helper
from services.flake_detection import detect_flakes
from services.flake_detection import detection_filing_util

from waterfall.test import wf_testcase

class DetectFlakes(wf_testcase.WaterfallTestCase):

  @mock.patch.object(detection_filing_util, 'CheckAndFileBugForDetectedFlake')
  def testCheckForIssueFilingForFlake(self, mock_file_fn):
    step_name = 'step'
    test_name = 'test'

    flake = Flake(step_name=step_name, test_name=test_name)
    flake.put()
    key = flake.key.urlsafe()

    flake.key.delete()
    with self.assertRaises(AssertionError):
      detect_flakes.CheckForIssueFilingForFlake(key)

    mock_file_fn.assert_not_called()
    flake.key.delete()

    flake = Flake(step_name=step_name, test_name=test_name)
    flake.put()
    key = flake.key.urlsafe()
    detect_flakes.CheckForIssueFilingForFlake(key)

    mock_file_fn.assert_called()
    flake.key.delete()

  def testCommitQueueToProjectId(self):
    self.assertEqual('webrtc', detect_flakes.CommitQueueToProjectId('webrtc/src'))
    self.assertEqual('v8', detect_flakes.CommitQueueToProjectId('chromium/v8/v8'))
    self.assertEqual('chromium', detect_flakes.CommitQueueToProjectId('chromium'))

  @mock.patch.object(deferred, 'defer')
  @mock.patch.object(bigquery_helper, 'RunQueryAndReturnResults')
  def testQueryAndStoreFlakes(self, mock_query_fn, mock_defer):
    flake = Flake(step_name='s', test_name='t', id='s/t')
    flake.put()

    step_name = 'step'
    test_name = 'test'

    mock_query_fn.return_value = [{
      'master_name': 'm',
      'builder_name': 'b',
      'step_name': step_name,
      'test_name': test_name,
      'build_number': 1,
      'build_id': 1,
      'cq_name': 'chromium'
    }]

    detect_flakes.QueryAndStoreFlakes()
    flakes = Flake.query().fetch()
    self.assertEqual(1, len(flakes))
    self.assertEqual(1, len(flakes[0].flake_occurrences))

    mock_defer.assert_called_once()

    flake.key.delete()

  @mock.patch.object(deferred, 'defer')
  @mock.patch.object(bigquery_helper, 'RunQueryAndReturnResults')
  def testQueryAndStoreFlakesCreateFlakeModel(self, mock_query_fn, mock_defer):
    step_name = 'step'
    test_name = 'test'

    mock_query_fn.return_value = [{
      'master_name': 'm',
      'builder_name': 'b',
      'step_name': step_name,
      'test_name': test_name,
      'build_number': 1,
      'build_id': 1,
      'cq_name': 'chromium'
    }]

    detect_flakes.QueryAndStoreFlakes()
    flakes = Flake.query(Flake.step_name == step_name,
                         Flake.test_name == test_name).fetch()
    self.assertEqual(1, len(flakes))
    self.assertEqual(1, len(flakes[0].flake_occurrences))

    mock_defer.assert_called_once()

    flakes[0].key.delete()



