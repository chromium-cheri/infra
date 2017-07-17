# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime

from google.appengine.ext import ndb

import main
from model.flake import Flake, FlakeOccurrence, FlakeType, FlakyRun, Issue
from model.build_run import BuildRun
from testing_utils import testing

class EraseFlakeTypesAndIssuesTestCase(testing.AppengineTestCase):
  app_module = main.app

  def test_erases_only_flake_types_and_issues(self):
    last_updated = datetime.datetime.now()

    FlakeType(project='chromium', step_name='fake_step', test_name=None,
              config=None, last_updated=last_updated).put()

    Issue(project='chromium', issue_id=1, flake_type_keys=[]).put()

    fake_build_key = BuildRun(buildnumber=1, result=1,
                              time_finished=last_updated).put()

    flake_run_key = FlakyRun(
        failure_run=fake_build_key,
        success_run=fake_build_key,
        failure_run_time_finished=last_updated,
        flakes=[
            FlakeOccurrence(name='fake_step', failure='fake_test_name'),
            FlakeOccurrence(name='fake_step2', failure='fake_test_name')
    ]).put()

    null_flake_run_key = ndb.Key('FlakyRun', 'fake-key')

    flake_key = Flake(issue_id=1, is_step=False, name='fake_test_name',
                      issue_last_updated=last_updated,
                      occurrences=[
                          flake_run_key,
                          null_flake_run_key,
                      ]).put()

    self.test_app.get('/erase_flake_types_and_issues')

    self.assertEqual(len(FlakeType.query().fetch()), 0)
    self.assertEqual(len(Issue.query().fetch()), 0)

    self.assertEqual(BuildRun.query().fetch(), [fake_build_key.get()])
    self.assertEqual(FlakyRun.query().fetch(), [flake_run_key.get()])
    self.assertEqual(Flake.query().fetch(), [flake_key.get()])
