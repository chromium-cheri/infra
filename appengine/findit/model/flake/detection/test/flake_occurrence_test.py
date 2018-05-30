# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime

from gae_libs.testcase import TestCase
from model.flake.detection.flake import Flake
from model.flake.detection.flake import Project
from model.flake.detection.flake_occurrence import CqFalseRejectionFlakeOccurrence


class CqFalseRejectionFlakeOccurrenceTest(TestCase):

  # Tests the |Get| method works properly.
  def testGet(self):
    project = Project.CHROMIUM
    step_name = 'step'
    test_name = 'test'
    flake = Flake.Create(project, step_name, test_name)
    flake.put()

    build_id = 123
    master_name = 'master'
    builder_name = 'builder'
    view_url = 'http://www.build.com'
    reference_succeeded_build_view_url = 'http://www.succeeded_build.com'
    time_happened = datetime.datetime(2018, 1, 1)

    flake_occurrence = CqFalseRejectionFlakeOccurrence(
        build_id=build_id,
        master_name=master_name,
        builder_name=builder_name,
        view_url=view_url,
        reference_succeeded_build_view_url=reference_succeeded_build_view_url,
        time_happened=time_happened,
        parent=flake.key)
    flake_occurrence.put()

    self.assertEqual(
        flake_occurrence,
        CqFalseRejectionFlakeOccurrence.Get(project, step_name, test_name,
                                            build_id))

  # Tests the |Create| method works properly.
  def testCreate(self):
    project = Project.CHROMIUM
    step_name = 'step'
    test_name = 'test'
    flake = Flake.Create(project, step_name, test_name)
    flake.put()

    build_id = 123
    master_name = 'master'
    builder_name = 'builder'
    view_url = 'http://www.build.com'
    reference_succeeded_build_view_url = 'http://www.succeeded_build.com'
    time_happened = datetime.datetime(2018, 1, 1)

    flake_occurrence = CqFalseRejectionFlakeOccurrence.Create(
        project=project,
        step_name=step_name,
        test_name=test_name,
        build_id=build_id,
        master_name=master_name,
        builder_name=builder_name,
        view_url=view_url,
        reference_succeeded_build_view_url=reference_succeeded_build_view_url,
        time_happened=time_happened)
    flake_occurrence.put()

    flake_occurrences = CqFalseRejectionFlakeOccurrence.query(
        CqFalseRejectionFlakeOccurrence.build_id == build_id,
        ancestor=flake.key).fetch()
    self.assertEqual(1, len(flake_occurrences))
    self.assertEqual(flake_occurrence, flake_occurrences[0])
    self.assertTrue(flake_occurrence.time_detected)
