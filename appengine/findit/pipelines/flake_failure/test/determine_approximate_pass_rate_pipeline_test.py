# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import datetime
import mock

from dto.flake_swarming_task_output import FlakeSwarmingTaskOutput
from dto.flakiness import Flakiness
from dto.swarming_task_error import SwarmingTaskError
from gae_libs import pipelines
from gae_libs.gitiles.cached_gitiles_repository import CachedGitilesRepository
from gae_libs.pipeline_wrapper import pipeline_handlers
from libs.gitiles.change_log import ChangeLog
from libs.gitiles.change_log import Contributor
from libs.list_of_basestring import ListOfBasestring
from model.flake.analysis.data_point import DataPoint
from pipelines.flake_failure.determine_approximate_pass_rate_pipeline import (
    _ReturnFlakinessInput)
from pipelines.flake_failure.determine_approximate_pass_rate_pipeline import (
    _ReturnFlakinessPipeline)
from pipelines.flake_failure.determine_approximate_pass_rate_pipeline import (
    AggregateFlakinessInput)
from pipelines.flake_failure.determine_approximate_pass_rate_pipeline import (
    AggregateFlakinessPipeline)
from pipelines.flake_failure.determine_approximate_pass_rate_pipeline import (
    DetermineApproximatePassRateInput)
from pipelines.flake_failure.determine_approximate_pass_rate_pipeline import (
    DetermineApproximatePassRatePipeline)
from pipelines.flake_failure.determine_approximate_pass_rate_pipeline import (
    DetermineApproximatePassRatePipelineWrapper)
from pipelines.flake_failure.get_isolate_sha_pipeline import (
    GetIsolateShaOutput)
from pipelines.flake_failure.run_flake_swarming_task_pipeline import (
    RunFlakeSwarmingTaskInput)
from pipelines.flake_failure.run_flake_swarming_task_pipeline import (
    RunFlakeSwarmingTaskPipeline)
from services.flake_failure import data_point_util
from services.flake_failure import flake_constants
from services.flake_failure import flakiness_util
from services.flake_failure import pass_rate_util
from waterfall.test.wf_testcase import WaterfallTestCase


class DetermineApproximatePassRatePipelineTest(WaterfallTestCase):
  app_module = pipeline_handlers._APP

  def testDetermineApproximatePassRateFirstRun(self):
    gitiles_project = 'chromium/src'
    bucket = 'ci'
    master_name = 'm'
    builder_name = 'b'
    reference_build_number = 123
    step_name = 's'
    test_name = 't'
    commit_position = 1000
    incoming_pass_count = 15
    iterations = 20
    isolate_sha = 'sha1'
    timeout_seconds = 3600
    revision = 'r1000'
    started_time = datetime(2018, 1, 1, 0, 0, 0)
    completed_time = datetime(2018, 1, 1, 1, 0, 0)
    build_url = 'url'
    task_id = 'task_id'
    try_job_url = None

    isolate_sha_output = GetIsolateShaOutput(
        build_number=None,
        build_url=build_url,
        isolate_sha=isolate_sha,
        try_job_url=try_job_url)

    determine_approximate_pass_rate_input = DetermineApproximatePassRateInput(
        builder_name=builder_name,
        commit_position=commit_position,
        flakiness_thus_far=None,
        get_isolate_sha_output=isolate_sha_output,
        master_name=master_name,
        previous_swarming_task_output=None,
        reference_build_number=reference_build_number,
        revision=revision,
        step_name=step_name,
        test_name=test_name)

    flake_swarming_task_input = RunFlakeSwarmingTaskInput(
        builder_name=builder_name,
        commit_position=commit_position,
        isolate_sha=isolate_sha,
        iterations=iterations,
        master_name=master_name,
        reference_build_number=reference_build_number,
        step_name=step_name,
        test_name=test_name,
        timeout_seconds=timeout_seconds)

    flake_swarming_task_output = FlakeSwarmingTaskOutput(
        error=None,
        pass_count=incoming_pass_count,
        iterations=iterations,
        completed_time=completed_time,
        started_time=started_time,
        task_id=task_id)

    initial_flakiness = Flakiness(
        gitiles_project=gitiles_project,
        bucket=bucket,
        legacy_master_name=master_name,
        builder_name=builder_name,
        build_number=None,
        step_name=step_name,
        test_name=test_name,
        build_url=build_url,
        commit_position=commit_position,
        commit_timestamp=None,
        total_test_run_seconds=0,
        error=None,
        failed_swarming_task_attempts=0,
        iterations=0,
        pass_rate=None,
        revision=revision,
        task_ids=ListOfBasestring.FromSerializable([]),
        try_job_url=try_job_url)

    expected_aggregate_flakiness_input = AggregateFlakinessInput(
        flakiness_thus_far=initial_flakiness,
        incoming_swarming_task_output=flake_swarming_task_output)

    expected_flakiness_output = Flakiness(
        gitiles_project=gitiles_project,
        bucket=bucket,
        legacy_master_name=master_name,
        builder_name=builder_name,
        step_name=step_name,
        test_name=test_name,
        build_number=None,
        build_url=build_url,
        commit_position=commit_position,
        commit_timestamp=None,
        total_test_run_seconds=3600,
        error=None,
        failed_swarming_task_attempts=0,
        iterations=iterations,
        pass_rate=0.5,
        revision=revision,
        try_job_url=try_job_url,
        task_ids=ListOfBasestring.FromSerializable([task_id]))

    recursive_input = DetermineApproximatePassRateInput(
        builder_name=builder_name,
        commit_position=commit_position,
        flakiness_thus_far=expected_flakiness_output,
        get_isolate_sha_output=isolate_sha_output,
        previous_swarming_task_output=flake_swarming_task_output,
        master_name=master_name,
        reference_build_number=reference_build_number,
        revision=revision,
        step_name=step_name,
        test_name=test_name)

    self.MockAsynchronousPipeline(RunFlakeSwarmingTaskPipeline,
                                  flake_swarming_task_input,
                                  flake_swarming_task_output)
    self.MockSynchronousPipeline(AggregateFlakinessPipeline,
                                 expected_aggregate_flakiness_input,
                                 expected_flakiness_output)
    self.MockGeneratorPipeline(DetermineApproximatePassRatePipelineWrapper,
                               recursive_input, None)

    pipeline_job = DetermineApproximatePassRatePipeline(
        determine_approximate_pass_rate_input)
    pipeline_job.start()
    self.execute_queued_tasks()

  @mock.patch.object(
      flakiness_util, 'MaximumSwarmingTaskRetriesReached', return_value=True)
  def testDetermineApproximatePassRateMaximumRetriesPerSwarmingTaskReached(
      self, _):
    gitiles_project = 'chromium/src'
    bucket = 'ci'
    master_name = 'm'
    builder_name = 'b'
    reference_build_number = 123
    step_name = 's'
    test_name = 't'
    commit_position = 1000
    incoming_pass_count = 15
    iterations = 30
    incoming_pass_rate = float(incoming_pass_count / iterations)
    isolate_sha = 'sha1'
    revision = 'r1000'
    task_id = 'task_id_2'
    started_time = datetime(2018, 1, 1, 0, 0, 0)
    completed_time = datetime(2018, 1, 1, 1, 0, 0)
    build_url = 'url'
    try_job_url = None
    swarming_task_error = SwarmingTaskError(code=1, message='error')

    isolate_sha_output = GetIsolateShaOutput(
        build_number=None,
        build_url=build_url,
        isolate_sha=isolate_sha,
        try_job_url=try_job_url)

    flakiness_thus_far = Flakiness(
        gitiles_project=gitiles_project,
        bucket=bucket,
        legacy_master_name=master_name,
        builder_name=builder_name,
        build_number=None,
        step_name=step_name,
        test_name=test_name,
        build_url=build_url,
        commit_position=commit_position,
        commit_timestamp=None,
        total_test_run_seconds=3600,
        error=None,
        failed_swarming_task_attempts=0,
        iterations=iterations,
        pass_rate=incoming_pass_rate,
        revision=revision,
        try_job_url=try_job_url,
        task_ids=ListOfBasestring.FromSerializable(['task_id_1']))

    expected_flakiness_thus_far = Flakiness(
        gitiles_project=gitiles_project,
        bucket=bucket,
        legacy_master_name=master_name,
        builder_name=builder_name,
        build_number=None,
        step_name=step_name,
        test_name=test_name,
        build_url=build_url,
        commit_position=commit_position,
        commit_timestamp=None,
        total_test_run_seconds=3600,
        error=swarming_task_error,
        failed_swarming_task_attempts=0,
        iterations=iterations,
        pass_rate=incoming_pass_rate,
        revision=revision,
        try_job_url=try_job_url,
        task_ids=ListOfBasestring.FromSerializable(['task_id_1']))

    incoming_flake_swarming_task_output = FlakeSwarmingTaskOutput(
        completed_time=completed_time,
        error=swarming_task_error,
        pass_count=incoming_pass_count,
        iterations=iterations,
        started_time=started_time,
        task_id=task_id)

    resulting_flakiness = Flakiness(
        gitiles_project=gitiles_project,
        bucket=bucket,
        legacy_master_name=master_name,
        builder_name=builder_name,
        build_number=None,
        step_name=step_name,
        test_name=test_name,
        build_url=build_url,
        commit_position=commit_position,
        commit_timestamp=datetime(2019, 1, 2),
        total_test_run_seconds=3600,
        error=swarming_task_error,
        failed_swarming_task_attempts=0,
        iterations=iterations,
        pass_rate=incoming_pass_rate,
        revision=revision,
        try_job_url=try_job_url,
        task_ids=ListOfBasestring.FromSerializable(['task_id_1']))

    expected_aggregate_flakiness_input = AggregateFlakinessInput(
        flakiness_thus_far=expected_flakiness_thus_far,
        incoming_swarming_task_output=None)

    determine_approximate_pass_rate_input = DetermineApproximatePassRateInput(
        builder_name=builder_name,
        commit_position=commit_position,
        flakiness_thus_far=flakiness_thus_far,
        get_isolate_sha_output=isolate_sha_output,
        master_name=master_name,
        previous_swarming_task_output=incoming_flake_swarming_task_output,
        reference_build_number=reference_build_number,
        revision=revision,
        step_name=step_name,
        test_name=test_name)

    self.MockSynchronousPipeline(AggregateFlakinessPipeline,
                                 expected_aggregate_flakiness_input,
                                 resulting_flakiness)

    pipeline_job = DetermineApproximatePassRatePipeline(
        determine_approximate_pass_rate_input)
    pipeline_job.start()
    self.execute_queued_tasks()

    pipeline_job = pipelines.pipeline.Pipeline.from_id(pipeline_job.pipeline_id)
    self.assertEqual(resulting_flakiness.ToSerializable(),
                     pipeline_job.outputs.default.value)

  @mock.patch.object(
      flakiness_util, 'MaximumIterationsReached', return_value=True)
  def testDetermineApproximatePassRateMaximumIterationsReached(self, _):
    gitiles_project = 'chromium/src'
    bucket = 'ci'
    master_name = 'm'
    builder_name = 'b'
    reference_build_number = 123
    step_name = 's'
    test_name = 't'
    commit_position = 1000
    incoming_pass_count = 15
    iterations = 30
    incoming_pass_rate = float(incoming_pass_count / iterations)
    isolate_sha = 'sha1'
    revision = 'r1000'
    task_id = 'task_id'
    started_time = datetime(2018, 1, 1, 0, 0, 0)
    completed_time = datetime(2018, 1, 1, 1, 0, 0)
    build_url = None
    try_job_url = 'url'

    isolate_sha_output = GetIsolateShaOutput(
        build_number=None,
        build_url=build_url,
        isolate_sha=isolate_sha,
        try_job_url=try_job_url)

    flakiness_thus_far = Flakiness(
        gitiles_project=gitiles_project,
        bucket=bucket,
        legacy_master_name=master_name,
        builder_name=builder_name,
        build_number=None,
        step_name=step_name,
        test_name=test_name,
        build_url=build_url,
        commit_position=commit_position,
        commit_timestamp=None,
        total_test_run_seconds=3600,
        error=None,
        failed_swarming_task_attempts=0,
        iterations=iterations,
        pass_rate=incoming_pass_rate,
        revision=revision,
        try_job_url=try_job_url,
        task_ids=ListOfBasestring.FromSerializable(['task_id_1']))

    flake_swarming_task_output = FlakeSwarmingTaskOutput(
        error=None,
        pass_count=incoming_pass_count,
        iterations=iterations,
        started_time=started_time,
        completed_time=completed_time,
        task_id=task_id)

    determine_approximate_pass_rate_input = DetermineApproximatePassRateInput(
        builder_name=builder_name,
        commit_position=commit_position,
        flakiness_thus_far=flakiness_thus_far,
        get_isolate_sha_output=isolate_sha_output,
        previous_swarming_task_output=flake_swarming_task_output,
        master_name=master_name,
        reference_build_number=reference_build_number,
        revision=revision,
        step_name=step_name,
        test_name=test_name)

    expected_aggregate_flakiness_input = AggregateFlakinessInput(
        flakiness_thus_far=flakiness_thus_far,
        incoming_swarming_task_output=None)

    expected_resulting_flakiness = Flakiness(
        gitiles_project=gitiles_project,
        bucket=bucket,
        legacy_master_name=master_name,
        builder_name=builder_name,
        build_number=None,
        step_name=step_name,
        test_name=test_name,
        build_url=build_url,
        commit_position=commit_position,
        commit_timestamp=datetime(2019, 1, 2),
        total_test_run_seconds=3600,
        error=None,
        failed_swarming_task_attempts=0,
        iterations=iterations,
        pass_rate=incoming_pass_rate,
        revision=revision,
        try_job_url=try_job_url,
        task_ids=ListOfBasestring.FromSerializable(['task_id_1']))

    self.MockSynchronousPipeline(AggregateFlakinessPipeline,
                                 expected_aggregate_flakiness_input,
                                 expected_resulting_flakiness)

    pipeline_job = DetermineApproximatePassRatePipeline(
        determine_approximate_pass_rate_input)
    pipeline_job.start()
    self.execute_queued_tasks()

    pipeline_job = pipelines.pipeline.Pipeline.from_id(pipeline_job.pipeline_id)
    self.assertEqual(expected_resulting_flakiness.ToSerializable(),
                     pipeline_job.outputs.default.value)

  @mock.patch.object(
      flakiness_util, 'MaximumIterationsReached', return_value=False)
  @mock.patch.object(pass_rate_util, 'TestDoesNotExist', return_value=True)
  def testDetermineApproximatePassRateTestDoesNotExist(self, *_):
    gitiles_project = 'chromium/src'
    bucket = 'ci'
    master_name = 'm'
    builder_name = 'b'
    reference_build_number = 123
    step_name = 's'
    test_name = 't'
    commit_position = 1000
    incoming_pass_count = 0
    iterations = 10
    incoming_pass_rate = flake_constants.PASS_RATE_TEST_NOT_FOUND
    isolate_sha = 'sha1'
    revision = 'r1000'
    task_id = 'task_id'
    started_time = datetime(2018, 1, 1, 0, 0, 0)
    completed_time = datetime(2018, 1, 1, 1, 0, 0)
    build_url = 'url'
    try_job_url = None

    flakiness_thus_far = Flakiness(
        gitiles_project=gitiles_project,
        bucket=bucket,
        legacy_master_name=master_name,
        builder_name=builder_name,
        build_number=None,
        step_name=step_name,
        test_name=test_name,
        build_url=build_url,
        commit_position=commit_position,
        commit_timestamp=None,
        total_test_run_seconds=3600,
        error=None,
        failed_swarming_task_attempts=0,
        iterations=iterations,
        pass_rate=incoming_pass_rate,
        revision=revision,
        try_job_url=try_job_url,
        task_ids=ListOfBasestring.FromSerializable(['task_id_1']))

    isolate_sha_output = GetIsolateShaOutput(
        build_number=None,
        build_url=build_url,
        isolate_sha=isolate_sha,
        try_job_url=try_job_url)

    flake_swarming_task_output = FlakeSwarmingTaskOutput(
        error=None,
        pass_count=incoming_pass_count,
        iterations=iterations,
        task_id=task_id,
        started_time=started_time,
        completed_time=completed_time)

    determine_approximate_pass_rate_input = DetermineApproximatePassRateInput(
        builder_name=builder_name,
        commit_position=commit_position,
        flakiness_thus_far=flakiness_thus_far,
        get_isolate_sha_output=isolate_sha_output,
        master_name=master_name,
        previous_swarming_task_output=flake_swarming_task_output,
        reference_build_number=reference_build_number,
        revision=revision,
        step_name=step_name,
        test_name=test_name)

    expected_resulting_flakiness = Flakiness(
        gitiles_project=gitiles_project,
        bucket=bucket,
        legacy_master_name=master_name,
        builder_name=builder_name,
        build_number=None,
        step_name=step_name,
        test_name=test_name,
        build_url=build_url,
        commit_position=commit_position,
        commit_timestamp=datetime(2019, 1, 2),
        total_test_run_seconds=3600,
        error=None,
        failed_swarming_task_attempts=0,
        iterations=iterations,
        pass_rate=incoming_pass_rate,
        revision=revision,
        try_job_url=try_job_url,
        task_ids=ListOfBasestring.FromSerializable(['task_id_1']))

    expected_aggregate_flakiness_input = AggregateFlakinessInput(
        flakiness_thus_far=flakiness_thus_far,
        incoming_swarming_task_output=None)

    self.MockSynchronousPipeline(AggregateFlakinessPipeline,
                                 expected_aggregate_flakiness_input,
                                 expected_resulting_flakiness)

    pipeline_job = DetermineApproximatePassRatePipeline(
        determine_approximate_pass_rate_input)
    pipeline_job.start()
    self.execute_queued_tasks()

    pipeline_job = pipelines.pipeline.Pipeline.from_id(pipeline_job.pipeline_id)
    self.assertEqual(expected_resulting_flakiness.ToSerializable(),
                     pipeline_job.outputs.default.value)

  @mock.patch.object(
      flakiness_util, 'MaximumIterationsReached', return_value=False)
  @mock.patch.object(pass_rate_util, 'TestDoesNotExist', return_value=False)
  @mock.patch.object(
      pass_rate_util, 'HasSufficientInformation', return_value=True)
  def testDetermineApproximatePassRateConverged(self, *_):
    gitiles_project = 'chromium/src'
    bucket = 'ci'
    master_name = 'm'
    builder_name = 'b'
    reference_build_number = 123
    step_name = 's'
    test_name = 't'
    commit_position = 1000
    incoming_pass_count = 15
    iterations = 30
    incoming_pass_rate = 0.5
    isolate_sha = 'sha1'
    revision = 'r1000'
    started_time = datetime(2018, 1, 1, 0, 0, 0)
    completed_time = datetime(2018, 1, 1, 1, 0, 0)
    build_url = 'url'
    try_job_url = None

    isolate_sha_output = GetIsolateShaOutput(
        build_number=None,
        build_url=None,
        isolate_sha=isolate_sha,
        try_job_url='url')

    flake_swarming_task_output = FlakeSwarmingTaskOutput(
        error=None,
        pass_count=incoming_pass_count,
        iterations=iterations,
        started_time=started_time,
        completed_time=completed_time,
        task_id='task_id')

    flakiness_thus_far = Flakiness(
        gitiles_project=gitiles_project,
        bucket=bucket,
        legacy_master_name=master_name,
        builder_name=builder_name,
        build_number=None,
        build_url=build_url,
        step_name=step_name,
        test_name=test_name,
        commit_position=commit_position,
        commit_timestamp=None,
        total_test_run_seconds=3600,
        error=None,
        failed_swarming_task_attempts=0,
        iterations=iterations,
        pass_rate=incoming_pass_rate,
        revision=revision,
        try_job_url=try_job_url,
        task_ids=ListOfBasestring.FromSerializable(['task_id_1']))

    determine_approximate_pass_rate_input = DetermineApproximatePassRateInput(
        builder_name=builder_name,
        commit_position=commit_position,
        get_isolate_sha_output=isolate_sha_output,
        flakiness_thus_far=flakiness_thus_far,
        previous_swarming_task_output=flake_swarming_task_output,
        master_name=master_name,
        reference_build_number=reference_build_number,
        revision=revision,
        step_name=step_name,
        test_name=test_name)

    expected_aggregate_flakiness_input = AggregateFlakinessInput(
        flakiness_thus_far=flakiness_thus_far,
        incoming_swarming_task_output=None)

    expected_aggregate_flakiness_output = Flakiness(
        gitiles_project=gitiles_project,
        bucket=bucket,
        legacy_master_name=master_name,
        builder_name=builder_name,
        build_number=None,
        step_name=step_name,
        test_name=test_name,
        build_url=build_url,
        commit_position=commit_position,
        commit_timestamp=datetime(2019, 1, 2),
        total_test_run_seconds=3600,
        error=None,
        failed_swarming_task_attempts=0,
        iterations=45,
        pass_rate=0.5,
        revision=revision,
        try_job_url=try_job_url,
        task_ids=ListOfBasestring.FromSerializable(['task_id_1']))

    self.MockSynchronousPipeline(AggregateFlakinessPipeline,
                                 expected_aggregate_flakiness_input,
                                 expected_aggregate_flakiness_output)
    pipeline_job = DetermineApproximatePassRatePipeline(
        determine_approximate_pass_rate_input)
    pipeline_job.start()
    self.execute_queued_tasks()

  @mock.patch.object(
      flakiness_util, 'MaximumIterationsReached', return_value=False)
  @mock.patch.object(pass_rate_util, 'TestDoesNotExist', return_value=False)
  @mock.patch.object(
      pass_rate_util, 'HasSufficientInformation', return_value=False)
  def testDetermineApproximatePassRateNotYetConverged(self, *_):
    gitiles_project = 'chromium/src'
    bucket = 'ci'
    master_name = 'm'
    builder_name = 'b'
    reference_build_number = 123
    step_name = 's'
    test_name = 't'
    commit_position = 1000
    incoming_pass_count = 15
    iterations_completed = 30
    expected_iterations = 15
    incoming_pass_rate = 0.5
    isolate_sha = 'sha1'
    revision = 'r1000'
    timeout_seconds = 3600
    started_time = datetime(2018, 1, 1, 0, 0, 0)
    completed_time = datetime(2018, 1, 1, 1, 0, 0)
    build_url = None
    try_job_url = 'url'

    isolate_sha_output = GetIsolateShaOutput(
        build_number=None,
        build_url=build_url,
        isolate_sha=isolate_sha,
        try_job_url=try_job_url)

    flakiness_thus_far = Flakiness(
        gitiles_project=gitiles_project,
        bucket=bucket,
        legacy_master_name=master_name,
        builder_name=builder_name,
        build_number=None,
        step_name=step_name,
        test_name=test_name,
        build_url=build_url,
        commit_position=commit_position,
        commit_timestamp=None,
        total_test_run_seconds=timeout_seconds,
        error=None,
        failed_swarming_task_attempts=0,
        iterations=iterations_completed,
        pass_rate=incoming_pass_rate,
        revision=revision,
        try_job_url=try_job_url,
        task_ids=ListOfBasestring.FromSerializable(['task_id_1']))

    incoming_flake_swarming_task_output = FlakeSwarmingTaskOutput(
        error=None,
        pass_count=incoming_pass_count,
        iterations=iterations_completed,
        started_time=started_time,
        completed_time=completed_time,
        task_id='task_id_2')

    expected_aggregate_flakiness_input = AggregateFlakinessInput(
        flakiness_thus_far=flakiness_thus_far,
        incoming_swarming_task_output=incoming_flake_swarming_task_output)

    expected_aggregate_flakiness_output = Flakiness(
        gitiles_project=gitiles_project,
        bucket=bucket,
        legacy_master_name=master_name,
        builder_name=builder_name,
        build_number=None,
        step_name=step_name,
        test_name=test_name,
        build_url=build_url,
        commit_position=commit_position,
        commit_timestamp=datetime(2019, 1, 2),
        total_test_run_seconds=timeout_seconds,
        error=None,
        failed_swarming_task_attempts=0,
        iterations=45,
        pass_rate=0.5,
        revision=revision,
        try_job_url=try_job_url,
        task_ids=ListOfBasestring.FromSerializable(['task_id_1']))

    determine_approximate_pass_rate_input = DetermineApproximatePassRateInput(
        builder_name=builder_name,
        commit_position=commit_position,
        flakiness_thus_far=flakiness_thus_far,
        get_isolate_sha_output=isolate_sha_output,
        master_name=master_name,
        previous_swarming_task_output=incoming_flake_swarming_task_output,
        reference_build_number=reference_build_number,
        revision=revision,
        step_name=step_name,
        test_name=test_name)

    flake_swarming_task_input = RunFlakeSwarmingTaskInput(
        builder_name=builder_name,
        commit_position=commit_position,
        isolate_sha=isolate_sha,
        iterations=expected_iterations,
        master_name=master_name,
        reference_build_number=reference_build_number,
        step_name=step_name,
        test_name=test_name,
        timeout_seconds=timeout_seconds)

    recursive_input = DetermineApproximatePassRateInput(
        builder_name=builder_name,
        commit_position=commit_position,
        flakiness_thus_far=expected_aggregate_flakiness_output,
        get_isolate_sha_output=isolate_sha_output,
        master_name=master_name,
        previous_swarming_task_output=incoming_flake_swarming_task_output,
        reference_build_number=reference_build_number,
        revision=revision,
        step_name=step_name,
        test_name=test_name)

    self.MockAsynchronousPipeline(RunFlakeSwarmingTaskPipeline,
                                  flake_swarming_task_input,
                                  incoming_flake_swarming_task_output)
    self.MockSynchronousPipeline(AggregateFlakinessPipeline,
                                 expected_aggregate_flakiness_input,
                                 expected_aggregate_flakiness_output)
    self.MockGeneratorPipeline(DetermineApproximatePassRatePipelineWrapper,
                               recursive_input, None)

    pipeline_job = DetermineApproximatePassRatePipeline(
        determine_approximate_pass_rate_input)
    pipeline_job.start()
    self.execute_queued_tasks()

  def testDetermineApproximatePassRateDataPointExists(self):
    gitiles_project = 'chromium/src'
    bucket = 'ci'
    master_name = 'm'
    builder_name = 'b'
    step_name = 's'
    test_name = 't'
    git_hash = 'a1b2c3'
    build_number = 123
    build_url = 'build_url'
    pass_rate = 0.5
    task_ids = ['task']
    commit_position = 1000
    try_job_url = 'try_job_url'
    iterations = 100
    elapsed_seconds = 300
    error = None
    commit_timestamp = datetime(2018, 12, 4)
    failed_swarming_task_attempts = 0
    isolate_sha = 'sha1'

    isolate_sha_output = GetIsolateShaOutput(
        build_number=build_number,
        build_url=build_url,
        isolate_sha=isolate_sha,
        try_job_url=try_job_url)

    DataPoint.CreateAndSave(
        gitiles_project,
        bucket,
        builder_name,
        step_name,
        test_name,
        git_hash,
        legacy_master_name=master_name,
        build_number=build_number,
        build_url=build_url,
        pass_rate=pass_rate,
        task_ids=task_ids,
        commit_position=commit_position,
        try_job_url=try_job_url,
        iterations=iterations,
        elapsed_seconds=elapsed_seconds,
        error=error,
        commit_timestamp=commit_timestamp,
        failed_swarming_task_attempts=failed_swarming_task_attempts)

    expected_flakiness = Flakiness(
        gitiles_project=gitiles_project,
        bucket=bucket,
        legacy_master_name=master_name,
        builder_name=builder_name,
        build_number=build_number,
        step_name=step_name,
        test_name=test_name,
        build_url=build_url,
        commit_position=commit_position,
        commit_timestamp=commit_timestamp,
        total_test_run_seconds=elapsed_seconds,
        error=error,
        failed_swarming_task_attempts=failed_swarming_task_attempts,
        iterations=iterations,
        pass_rate=pass_rate,
        revision=git_hash,
        try_job_url=try_job_url,
        task_ids=ListOfBasestring.FromSerializable(task_ids))

    determine_approximate_pass_rate_input = DetermineApproximatePassRateInput(
        builder_name=builder_name,
        commit_position=commit_position,
        flakiness_thus_far=None,
        get_isolate_sha_output=isolate_sha_output,
        master_name=master_name,
        previous_swarming_task_output=None,
        reference_build_number=build_number,
        revision=git_hash,
        step_name=step_name,
        test_name=test_name)

    return_flakiness_input = _ReturnFlakinessInput(flakiness=expected_flakiness)

    self.MockSynchronousPipeline(_ReturnFlakinessPipeline,
                                 return_flakiness_input, expected_flakiness)

    pipeline_job = DetermineApproximatePassRatePipeline(
        determine_approximate_pass_rate_input)
    pipeline_job.start()
    self.execute_queued_tasks()

    pipeline_job = pipelines.pipeline.Pipeline.from_id(pipeline_job.pipeline_id)
    self.assertEqual(expected_flakiness.ToSerializable(),
                     pipeline_job.outputs.default.value)

  def testDetermineApproximatePassRatePipelineWrapper(self):
    gitiles_project = 'chromium/src'
    bucket = 'ci'
    master_name = 'm'
    builder_name = 'b'
    reference_build_number = 123
    step_name = 's'
    test_name = 't'
    commit_position = 1000
    incoming_pass_rate = 0.5
    isolate_sha = 'sha1'
    revision = 'r1000'
    build_url = None
    try_job_url = 'url'

    isolate_sha_output = GetIsolateShaOutput(
        build_number=None,
        build_url=build_url,
        isolate_sha=isolate_sha,
        try_job_url=try_job_url)

    flakiness_thus_far = Flakiness(
        gitiles_project=gitiles_project,
        bucket=bucket,
        legacy_master_name=master_name,
        builder_name=builder_name,
        build_number=None,
        step_name=step_name,
        test_name=test_name,
        build_url=build_url,
        commit_position=commit_position,
        commit_timestamp=None,
        total_test_run_seconds=60,
        error=None,
        failed_swarming_task_attempts=0,
        iterations=10,
        pass_rate=incoming_pass_rate,
        revision=revision,
        try_job_url=try_job_url,
        task_ids=ListOfBasestring.FromSerializable(['task_id_1']))

    determine_approximate_pass_rate_input = DetermineApproximatePassRateInput(
        builder_name=builder_name,
        commit_position=commit_position,
        get_isolate_sha_output=isolate_sha_output,
        flakiness_thus_far=flakiness_thus_far,
        master_name=master_name,
        previous_swarming_task_output=None,
        reference_build_number=reference_build_number,
        revision=revision,
        step_name=step_name,
        test_name=test_name)

    self.MockGeneratorPipeline(DetermineApproximatePassRatePipeline,
                               determine_approximate_pass_rate_input, None)

    pipeline_job = DetermineApproximatePassRatePipelineWrapper(
        determine_approximate_pass_rate_input)
    pipeline_job.start()
    self.execute_queued_tasks()

  @mock.patch.object(flakiness_util, 'UpdateFlakiness')
  def testAggregateFlakinessPipelineNewIncomingData(self, mock_update):
    flakiness_thus_far = Flakiness(
        gitiles_project='chromium/src',
        bucket='ci',
        legacy_master_name='m',
        builder_name='b',
        build_number=None,
        step_name='s',
        test_name='t',
        build_url='url',
        commit_position=1000,
        commit_timestamp=None,
        total_test_run_seconds=60,
        error=None,
        failed_swarming_task_attempts=0,
        iterations=10,
        pass_rate=0.5,
        revision='r1000',
        try_job_url='url',
        task_ids=ListOfBasestring.FromSerializable(['task_id_1']))

    flake_swarming_task_output = FlakeSwarmingTaskOutput(
        error=None,
        pass_count=5,
        iterations=10,
        completed_time=None,
        started_time=None,
        task_id='task_id_1')

    aggregate_flakiness_pipeline_input = AggregateFlakinessInput(
        flakiness_thus_far=flakiness_thus_far,
        incoming_swarming_task_output=flake_swarming_task_output)

    pipeline_job = AggregateFlakinessPipeline(
        aggregate_flakiness_pipeline_input)
    pipeline_job.start()
    self.execute_queued_tasks()

    mock_update.assert_called_once_with(flakiness_thus_far,
                                        flake_swarming_task_output)

  @mock.patch.object(CachedGitilesRepository, 'GetChangeLog')
  @mock.patch.object(data_point_util, 'ConvertFlakinessToDataPointAndSave')
  def testAggregateFlakinessPipelineNoNewFlakinessWithErrorDoesNotSave(
      self, mock_save, mock_change_log):
    revision = 'r1000'
    expected_time = datetime(2019, 1, 2, 0, 0, 0)
    committer = Contributor(name='name', email='email', time=expected_time)
    change_log = ChangeLog(None, committer, revision, None, None, None, None,
                           None)
    mock_change_log.return_value = change_log

    # Flakiness already has an error. Do not save to ndb.
    flakiness_thus_far = Flakiness(
        gitiles_project='chromium/src',
        bucket='ci',
        legacy_master_name='m',
        builder_name='b',
        build_number=None,
        step_name='s',
        test_name='t',
        build_url='url',
        commit_position=1000,
        commit_timestamp=None,
        total_test_run_seconds=60,
        error=SwarmingTaskError(code=1, message='m'),
        failed_swarming_task_attempts=0,
        iterations=10,
        pass_rate=0.5,
        revision=revision,
        try_job_url='url',
        task_ids=ListOfBasestring.FromSerializable(['task_id_1']))

    # |commit_timestamp| should still be updated however.
    expected_flakiness = Flakiness(
        gitiles_project='chromium/src',
        bucket='ci',
        legacy_master_name='m',
        builder_name='b',
        build_number=None,
        step_name='s',
        test_name='t',
        build_url='url',
        commit_position=1000,
        commit_timestamp=expected_time,
        total_test_run_seconds=60,
        error=SwarmingTaskError(code=1, message='m'),
        failed_swarming_task_attempts=0,
        iterations=10,
        pass_rate=0.5,
        revision=revision,
        try_job_url='url',
        task_ids=ListOfBasestring.FromSerializable(['task_id_1']))

    aggregate_flakiness_pipeline_input = AggregateFlakinessInput(
        flakiness_thus_far=flakiness_thus_far,
        incoming_swarming_task_output=None)

    pipeline_job = AggregateFlakinessPipeline(
        aggregate_flakiness_pipeline_input)
    pipeline_job.start()
    self.execute_queued_tasks()

    mock_save.assert_not_called()
    pipeline_job = pipelines.pipeline.Pipeline.from_id(pipeline_job.pipeline_id)
    self.assertEqual(expected_flakiness.ToSerializable(),
                     pipeline_job.outputs.default.value)

  @mock.patch.object(CachedGitilesRepository, 'GetChangeLog')
  @mock.patch.object(data_point_util, 'ConvertFlakinessToDataPointAndSave')
  def testAggregateFlakinessPipelineNoNewFlakinessShouldSave(
      self, mock_save, mock_change_log):
    revision = 'r1000'
    expected_time = datetime(2019, 1, 2, 0, 0, 0)
    committer = Contributor(name='name', email='email', time=expected_time)
    change_log = ChangeLog(None, committer, revision, None, None, None, None,
                           None)
    mock_change_log.return_value = change_log

    # No error, should save to ndb.
    flakiness_thus_far = Flakiness(
        gitiles_project='chromium/src',
        bucket='ci',
        legacy_master_name='m',
        builder_name='b',
        build_number=None,
        step_name='s',
        test_name='t',
        build_url='url',
        commit_position=1000,
        commit_timestamp=None,
        total_test_run_seconds=60,
        error=None,
        failed_swarming_task_attempts=0,
        iterations=10,
        pass_rate=0.5,
        revision=revision,
        try_job_url='url',
        task_ids=ListOfBasestring.FromSerializable(['task_id_1']))

    expected_flakiness = Flakiness(
        gitiles_project='chromium/src',
        bucket='ci',
        legacy_master_name='m',
        builder_name='b',
        build_number=None,
        step_name='s',
        test_name='t',
        build_url='url',
        commit_position=1000,
        commit_timestamp=expected_time,
        total_test_run_seconds=60,
        error=None,
        failed_swarming_task_attempts=0,
        iterations=10,
        pass_rate=0.5,
        revision=revision,
        try_job_url='url',
        task_ids=ListOfBasestring.FromSerializable(['task_id_1']))

    aggregate_flakiness_pipeline_input = AggregateFlakinessInput(
        flakiness_thus_far=flakiness_thus_far,
        incoming_swarming_task_output=None)

    pipeline_job = AggregateFlakinessPipeline(
        aggregate_flakiness_pipeline_input)
    pipeline_job.start()
    self.execute_queued_tasks()

    mock_save.assert_called_once_with(expected_flakiness)
    pipeline_job = pipelines.pipeline.Pipeline.from_id(pipeline_job.pipeline_id)
    self.assertEqual(expected_flakiness.ToSerializable(),
                     pipeline_job.outputs.default.value)

  def testReturnFlakinessPipeline(self):
    expected_flakiness = Flakiness(
        gitiles_project='chromium/src',
        bucket='ci',
        legacy_master_name='m',
        builder_name='b',
        build_number=None,
        step_name='s',
        test_name='t',
        build_url='url',
        commit_position=1000,
        commit_timestamp=datetime(2019, 1, 2),
        total_test_run_seconds=60,
        error=None,
        failed_swarming_task_attempts=0,
        iterations=10,
        pass_rate=0.5,
        revision='r1000',
        try_job_url='url',
        task_ids=ListOfBasestring.FromSerializable(['task_id_1']))

    return_flakiness_input = _ReturnFlakinessInput(flakiness=expected_flakiness)

    pipeline_job = _ReturnFlakinessPipeline(return_flakiness_input)
    pipeline_job.start()
    self.execute_queued_tasks()

    pipeline_job = pipelines.pipeline.Pipeline.from_id(pipeline_job.pipeline_id)
    self.assertEqual(expected_flakiness.ToSerializable(),
                     pipeline_job.outputs.default.value)
