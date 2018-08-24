# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock

from dto.flakiness import Flakiness
from gae_libs.pipeline_wrapper import pipeline_handlers
from libs.list_of_basestring import ListOfBasestring
from model.flake.master_flake_analysis import DataPoint
from model.flake.master_flake_analysis import MasterFlakeAnalysis
from pipelines.flake_failure.save_post_analysis_data_point_pipeline import (
    SavePostAnalysisDataPointInput)
from pipelines.flake_failure.save_post_analysis_data_point_pipeline import (
    SavePostAnalysisDataPointPipeline)
from services.flake_failure import data_point_util
from waterfall.test.wf_testcase import WaterfallTestCase


class SavePostAnalysisDataPointPipelineTest(WaterfallTestCase):
  app_module = pipeline_handlers._APP

  @mock.patch.object(data_point_util, 'ConvertFlakinessToDataPoint')
  def testSavePostAnalysisDataPointPipeline(self, mocked_convert):
    analysis = MasterFlakeAnalysis.Create('m', 'b', 123, 's', 't')
    analysis.Save()

    commit_position = 1000
    pass_rate = 0.5

    flakiness = Flakiness(
        build_url='url',
        commit_position=commit_position,
        total_test_run_seconds=100,
        error=None,
        failed_swarming_task_attempts=0,
        iterations=50,
        pass_rate=pass_rate,
        revision='r1000',
        try_job_url=None,
        task_ids=ListOfBasestring.FromSerializable(['task_id']))

    converted_data_point = DataPoint.Create(
        pass_rate=pass_rate, commit_position=commit_position)
    mocked_convert.return_value = converted_data_point

    save_post_analysis_data_point_input = SavePostAnalysisDataPointInput(
        analysis_urlsafe_key=analysis.key.urlsafe(), flakiness=flakiness)

    pipeline_job = SavePostAnalysisDataPointPipeline(
        save_post_analysis_data_point_input)
    pipeline_job.start()
    self.execute_queued_tasks()

    mocked_convert.assert_called_once_with(flakiness)
    self.assertEqual(1, len(analysis.post_analysis_data_points))
    self.assertEqual(converted_data_point,
                     analysis.post_analysis_data_points[0])
