# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime

from gae_libs.testcase import TestCase
from model.flake.detection.flake import Flake
from model.flake.detection.flake_occurrence import CqFalseRejectionFlakeOccurrence


class CqFalseRejectionFlakeOccurrenceTest(TestCase):

  def testCreate(self):
    project = 'chromium'
    step_name = 'step'
    test_type = 'type'
    test_name = 'test'
    flake = Flake.Create(project, step_name, test_type, test_name)
    flake.put()

    build_id = 123
    bucket = 'try'
    builder = 'luci builder'
    master_name = 'buildbot master'
    builder_name = 'buildbot builder'
    equivalent_succeeded_build_id = 456
    time_happened = datetime.datetime(2018, 1, 1)

    flake_occurrence = CqFalseRejectionFlakeOccurrence.Create(
        build_id=build_id,
        bucket=bucket,
        builder=builder,
        master_name=master_name,
        builder_name=builder_name,
        equivalent_succeeded_build_id=equivalent_succeeded_build_id,
        time_happened=time_happened,
        parent_flake_key=flake.key)
    flake_occurrence.put()

    flake_occurrences = CqFalseRejectionFlakeOccurrence.query(
        CqFalseRejectionFlakeOccurrence.time_happened == time_happened,
        ancestor=flake.key).fetch()
    self.assertEqual(1, len(flake_occurrences))
    self.assertEqual(flake_occurrence, flake_occurrences[0])
    self.assertTrue(flake_occurrence.time_detected)
