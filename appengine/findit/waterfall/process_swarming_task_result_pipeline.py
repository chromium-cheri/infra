# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb

from model import result_status
from model.wf_analysis import WfAnalysis
from model.wf_swarming_task import WfSwarmingTask
from waterfall.process_base_swarming_task_result_pipeline import (
    ProcessBaseSwarmingTaskResultPipeline)


class ProcessSwarmingTaskResultPipeline(ProcessBaseSwarmingTaskResultPipeline):
  """A pipeline for monitoring swarming task and processing task result.

  This pipeline waits for result for a swarming task and processes the result to
  generate a dict for statuses for each test run.
  """

  # Arguments number differs from overridden method - pylint: disable=W0221
  def _GetArgs(self, master_name, builder_name, build_number,
               step_name):
    return master_name, builder_name, build_number, step_name

  # Arguments number differs from overridden method - pylint: disable=W0221
  def _GetSwarmingTask(self, master_name, builder_name, build_number,
                       step_name):
    # Gets the appropriate kind of swarming task (WfSwarmingTask).
    return WfSwarmingTask.Get(master_name, builder_name, build_number,
                              step_name)

  def _GetPipelineResult(self, step_name, step_name_no_platform, task):
    return step_name, (step_name_no_platform, task.reliable_tests)

  @ndb.transactional
  def _UpdateAnalysisWithFlakeInfo(
      self, master_name, builder_name, build_number, step_name, task):

    if not task.flaky_tests:
      return

    analysis = WfAnalysis.Get(master_name, builder_name, build_number)
    if not analysis or not analysis.result:
      return

    all_flaked = True
    flaky_step_updated = False
    for failure in analysis.result.get('failures', {}):
      if flaky_step_updated and not all_flaked:
        # The flake info is updated and we found non-flaky test, no need to loop
        # through the rest failures.
        break

      if failure.get('step_name') == step_name:
        # Updates flake info.
        all_tests_flaked = True
        for test in failure.get('tests', []):
          if test.get('test_name') in task.flaky_tests:
            test['flaky'] = True
          else:
            all_tests_flaked = False

        failure['flaky'] = all_tests_flaked
        if not all_tests_flaked:
          all_flaked = False
        flaky_step_updated = True
      else:
        # Checks all other steps to see if all failed steps/ tests are flaky.
        if not failure.get('flaky'):
          print 'reached'
          all_flaked = False

    if all_flaked:
      analysis.result_status = result_status.FLAKY
    analysis.put()
