# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime
import json
import mock
import webapp2

from gae_libs import dashboard_util
from handlers.flake.detection import list_detected_flakes
from model.flake.flake import Flake
from model.flake.flake_issue import FlakeIssue
from model.flake.detection.flake_occurrence import (
    CQFalseRejectionFlakeOccurrence)
from waterfall.test.wf_testcase import WaterfallTestCase


class ListDetectedFlakesTest(WaterfallTestCase):
  app_module = webapp2.WSGIApplication(
      [
          ('/flake/detection/ui/list-flakes',
           list_detected_flakes.ListDetectedFlakes),
      ],
      debug=True)

  def setUp(self):
    super(ListDetectedFlakesTest, self).setUp()

    self.flake_issue = FlakeIssue.Create(
        monorail_project='chromium', issue_id=900)
    self.flake_issue.last_updated_time = datetime.datetime(2018, 1, 1)
    self.flake_issue.put()

    luci_project = 'chromium'
    step_name = 'step'
    test_name = 'test'
    normalized_step_name = 'normalized_step_name'
    normalized_test_name = 'normalized_test_name'
    self.flake1 = Flake.Create(
        luci_project=luci_project,
        normalized_step_name=normalized_step_name,
        normalized_test_name=normalized_test_name)

    self.flake1.flake_issue_key = self.flake_issue.key
    self.flake1.put()

    build_id = 123
    luci_bucket = 'try'
    luci_builder = 'luci builder'
    legacy_master_name = 'buildbot master'
    legacy_build_number = 999
    reference_succeeded_build_id = 456
    time_happened = datetime.datetime(2018, 1, 1)
    gerrit_cl_id = 98765
    self.occurrence = CQFalseRejectionFlakeOccurrence.Create(
        build_id=build_id,
        step_name=step_name,
        test_name=test_name,
        luci_project=luci_project,
        luci_bucket=luci_bucket,
        luci_builder=luci_builder,
        legacy_master_name=legacy_master_name,
        legacy_build_number=legacy_build_number,
        reference_succeeded_build_id=reference_succeeded_build_id,
        time_happened=time_happened,
        gerrit_cl_id=gerrit_cl_id,
        parent_flake_key=self.flake1.key)
    self.occurrence.put()

    self.flake2 = Flake.Create(
        luci_project=luci_project,
        normalized_step_name=normalized_step_name,
        normalized_test_name='another_test')
    self.flake2.put()

  @mock.patch.object(dashboard_util, 'GetPagedResults')
  def testListDetectedFlakes(self, mocked_fn):

    flakes = [self.flake1, self.flake2]
    mocked_fn.return_value = flakes, '', ''

    response = self.test_app.get(
        '/flake/detection/ui/list-flakes',
        params={
            'format': 'json',
        },
        status=200)

    flake_dict = self.flake1.to_dict()
    flake_dict['flake_urlsafe_key'] = self.flake1.key.urlsafe()
    flake_dict['flake_issue'] = self.flake_issue.to_dict()
    flake_dict['flake_issue']['issue_link'] = FlakeIssue.GetLinkForIssue(
        self.flake_issue.monorail_project, self.flake_issue.issue_id)
    flake_dict['false_rejection_count'] = 1

    self.assertEqual(
        json.dumps(
            {
                'flakes_data': [flake_dict],
                'prev_cursor': '',
                'cursor': '',
                'step_name_filter': '',
                'test_name_filter': '',
            },
            default=str), response.body)

  def testGetFlakeFilterQueryWithFilters(self):
    normalized_step_name = 'normalized_step_name'
    normalized_test_name = 'normalized_test_name'
    self.assertEqual([self.flake1],
                     list_detected_flakes._GetFlakeFilterQuery(
                         Flake.query(), normalized_step_name,
                         normalized_test_name).fetch())
