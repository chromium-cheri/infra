# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock

from google.appengine.ext import ndb

from common.waterfall import buildbucket_client
from gae_libs import token
from model.flake.flake_try_job import FlakeTryJob
from model.flake.flake_try_job_data import FlakeTryJobData
from model.wf_build import WfBuild
from services import try_job as try_job_service
from waterfall.flake.schedule_flake_try_job_pipeline import (
    ScheduleFlakeTryJobPipeline)
from waterfall.test import wf_testcase


class ScheduleFlakeTryJobPipelineTest(wf_testcase.WaterfallTestCase):

  def setUp(self):
    super(ScheduleFlakeTryJobPipelineTest, self).setUp()
    self.mock_select = mock.patch('services.swarmbot_util.AssignWarmCacheHost')
    self.mock_select.start()

  def tearDown(self):
    self.mock_select.stop()
    super(ScheduleFlakeTryJobPipelineTest, self).tearDown()

  def testScheduleFlakeTryJobFromOldPipelines(self):
    master_name = 'm'
    builder_name = 'b'
    build_number = 1
    step_name = 's'
    test_name = 't'
    git_hash = 'a1b2c3d4'
    build_id = '1'
    analysis_key = ndb.Key('key', 1)
    build = WfBuild.Create(master_name, builder_name, build_number)
    build.data = {
        'properties': {
            'parent_mastername': 'pm',
            'parent_buildername': 'pb'
        }
    }
    build.put()

    FlakeTryJob.Create(master_name, builder_name, step_name, test_name,
                       git_hash).put()

    try_job_pipeline = ScheduleFlakeTryJobPipeline()

    try_job_id = None
    with self.assertRaises(AssertionError):
      try_job_id = try_job_pipeline.run(master_name, builder_name, step_name,
                                        test_name, git_hash,
                                        analysis_key.urlsafe(), None, None)

    try_job = FlakeTryJob.Get(master_name, builder_name, step_name, test_name,
                              git_hash)
    try_job_data = FlakeTryJobData.Get(build_id)

    self.assertIsNone(try_job_id)
    self.assertEqual([], try_job.flake_results)
    self.assertFalse(build_id in try_job.try_job_ids)
    self.assertIsNone(try_job_data)
