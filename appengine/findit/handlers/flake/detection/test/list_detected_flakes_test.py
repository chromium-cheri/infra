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

  @mock.patch.object(dashboard_util, 'GetPagedResults')
  def testListDetectedFlakes(self, mocked_fn):
    flake_issue = FlakeIssue.Create(monorail_project='chromium', issue_id=900)
    flake_issue.last_updated_time = datetime.datetime(2018, 1, 1)
    flake_issue.put()

    luci_project = 'chromium'
    step_name = 'step'
    test_name = 'test'
    normalized_step_name = 'normalized_step_name'
    normalized_test_name = 'normalized_test_name'
    flake = Flake.Create(
        luci_project=luci_project,
        normalized_step_name=normalized_step_name,
        normalized_test_name=normalized_test_name)

    flake.flake_issue_key = flake_issue.key
    flake.put()

    build_id = 123
    luci_bucket = 'try'
    luci_builder = 'luci builder'
    legacy_master_name = 'buildbot master'
    legacy_build_number = 999
    reference_succeeded_build_id = 456
    time_happened = datetime.datetime(2018, 1, 1)
    gerrit_cl_id = 98765
    occurrence = CQFalseRejectionFlakeOccurrence.Create(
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
        parent_flake_key=flake.key)
    occurrence.put()

    flake2 = Flake.Create(
        luci_project=luci_project,
        normalized_step_name=normalized_step_name,
        normalized_test_name='another_test')
    flake2.put()

    flakes = [flake, flake2]
    mocked_fn.return_value = flakes, '', ''

    response = self.test_app.get(
        '/flake/detection/ui/list-flakes',
        params={
            'format': 'json',
        },
        status=200)

    flake_dict = flake.to_dict()
    flake_dict['flake_urlsafe_key'] = flake.key.urlsafe()
    flake_dict['occurrences'] = [occurrence.to_dict()]
    flake_dict['flake_issue'] = flake_issue.to_dict()
    flake_dict['flake_issue']['issue_link'] = FlakeIssue.GetLinkForIssue(
        flake_issue.monorail_project, flake_issue.issue_id)
    for occurrence in flake_dict['occurrences']:
      occurrence['build_id'] = str(occurrence['build_id'])
      occurrence['reference_succeeded_build_id'] = str(
          occurrence['reference_succeeded_build_id'])

    self.assertEqual(
        json.dumps(
            {
                'flakes_data': [flake_dict],
                'prev_cursor': '',
                'cursor': ''
            },
            default=str), response.body)
