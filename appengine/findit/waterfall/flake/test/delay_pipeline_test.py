# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import copy
import mock

from common import constants
from gae_libs.pipeline_wrapper import pipeline_handlers
from libs import analysis_status

from model.flake.flake_swarming_task import FlakeSwarmingTask
from model.flake.master_flake_analysis import DataPoint
from model.flake.master_flake_analysis import MasterFlakeAnalysis

from waterfall import swarming_util
from waterfall.flake import confidence
from waterfall.flake import lookback_algorithm
from waterfall.flake import next_build_number_pipeline
from waterfall.flake.next_build_number_pipeline import NextBuildNumberPipeline
from waterfall.flake.update_flake_bug_pipeline import UpdateFlakeBugPipeline
from waterfall.flake.delay_pipeline import DelayPipeline
from waterfall.test import wf_testcase
from waterfall.test.wf_testcase import DEFAULT_CONFIG_DATA


class DelayPipelineTest(wf_testcase.WaterfallTestCase):
  app_module = pipeline_handlers._APP

  def testDelayPipeline(self):
    delay_pipeline = DelayPipeline(seconds=0)
    delay_pipeline.start_test()
    delay_pipeline.start(queue_name=constants.DEFAULT_QUEUE)
    self.execute_queued_tasks()