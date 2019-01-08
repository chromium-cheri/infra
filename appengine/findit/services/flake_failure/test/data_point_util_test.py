# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import datetime

from dto.flakiness import Flakiness
from libs.list_of_basestring import ListOfBasestring
from model.flake.analysis.data_point import DataPoint
from services.flake_failure import data_point_util
from waterfall.test import wf_testcase


class DataPointUtilTest(wf_testcase.WaterfallTestCase):

  def testConvertFlakinessToDataPoint(self):
    gitiles_project = 'chromium/src'
    bucket = 'ci'
    legacy_master_name = 'm'
    builder_name = 'b'
    step_name = 's'
    test_name = 't'
    build_url = 'url'
    commit_position = 1000
    commit_timestamp = datetime(2019, 1, 2)
    total_test_run_seconds = 60
    failed_swarming_task_attempts = 0
    iterations = 10
    pass_rate = 0.3
    revision = 'r1000'
    try_job_url = None
    task_id = 'task_id'

    flakiness = Flakiness(
        gitiles_project=gitiles_project,
        bucket=bucket,
        legacy_master_name=legacy_master_name,
        builder_name=builder_name,
        step_name=step_name,
        test_name=test_name,
        build_number=None,
        build_url=build_url,
        commit_position=commit_position,
        commit_timestamp=commit_timestamp,
        total_test_run_seconds=total_test_run_seconds,
        error=None,
        failed_swarming_task_attempts=failed_swarming_task_attempts,
        iterations=iterations,
        pass_rate=pass_rate,
        revision=revision,
        try_job_url=try_job_url,
        task_ids=ListOfBasestring.FromSerializable([task_id]))

    expected_data_point = DataPoint.Create(
        gitiles_project=gitiles_project,
        bucket=bucket,
        legacy_master_name=legacy_master_name,
        builder_name=builder_name,
        step_name=step_name,
        test_name=test_name,
        build_url=build_url,
        commit_position=commit_position,
        commit_timestamp=commit_timestamp,
        elapsed_seconds=total_test_run_seconds,
        failed_swarming_task_attempts=failed_swarming_task_attempts,
        iterations=iterations,
        pass_rate=pass_rate,
        git_hash=revision,
        try_job_url=try_job_url,
        task_ids=[task_id])

    data_point = data_point_util.ConvertFlakinessToDataPoint(flakiness)
    self.assertEqual(expected_data_point, data_point)

  def testConvertFlakinessToDataPointAndSave(self):
    gitiles_project = 'chromium/src'
    bucket = 'ci'
    legacy_master_name = 'm'
    builder_name = 'b'
    step_name = 's'
    test_name = 't'
    build_url = 'url'
    commit_position = 1000
    commit_timestamp = datetime(2019, 1, 2)
    total_test_run_seconds = 60
    failed_swarming_task_attempts = 0
    iterations = 10
    pass_rate = 0.3
    revision = 'r1000'
    try_job_url = None
    task_id = 'task_id'

    flakiness = Flakiness(
        gitiles_project=gitiles_project,
        bucket=bucket,
        legacy_master_name=legacy_master_name,
        builder_name=builder_name,
        step_name=step_name,
        test_name=test_name,
        build_number=None,
        build_url=build_url,
        commit_position=commit_position,
        commit_timestamp=commit_timestamp,
        total_test_run_seconds=total_test_run_seconds,
        error=None,
        failed_swarming_task_attempts=failed_swarming_task_attempts,
        iterations=iterations,
        pass_rate=pass_rate,
        revision=revision,
        try_job_url=try_job_url,
        task_ids=ListOfBasestring.FromSerializable([task_id]))

    data_point = data_point_util.ConvertFlakinessToDataPointAndSave(flakiness)
    self.assertEqual(
        data_point,
        DataPoint.Get(gitiles_project, bucket, builder_name, step_name,
                      test_name, revision))

  def testConvertDataPointToFlakiness(self):
    gitiles_project = 'chromium/src'
    bucket = 'ci'
    builder_name = 'b'
    step_name = 's'
    test_name = 't'
    git_hash = 'a1b2c3'
    legacy_master_name = 'm'
    build_number = 123
    build_url = 'url'
    pass_rate = 0.5
    task_ids = ['task_1']
    commit_position = 1000
    try_job_url = 'url'
    iterations = 10
    elapsed_seconds = 3600
    error = None
    commit_timestamp = datetime(2019, 1, 2)
    failed_swarming_task_attempts = 0

    data_point = DataPoint.CreateAndSave(
        gitiles_project=gitiles_project,
        bucket=bucket,
        builder_name=builder_name,
        step_name=step_name,
        test_name=test_name,
        git_hash=git_hash,
        legacy_master_name=legacy_master_name,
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
        builder_name=builder_name,
        step_name=step_name,
        test_name=test_name,
        revision=git_hash,
        legacy_master_name=legacy_master_name,
        build_number=build_number,
        build_url=build_url,
        pass_rate=pass_rate,
        task_ids=ListOfBasestring.FromSerializable(task_ids),
        commit_position=commit_position,
        try_job_url=try_job_url,
        iterations=iterations,
        total_test_run_seconds=elapsed_seconds,
        error=error,
        commit_timestamp=commit_timestamp,
        failed_swarming_task_attempts=failed_swarming_task_attempts)

    self.assertEqual(expected_flakiness,
                     data_point_util.ConvertDataPointToFlakiness(data_point))

  def testHasSeriesOfFullyStablePointsPrecedingCommitPosition(self):
    self.assertFalse(  # Not enough data points.
        data_point_util.HasSeriesOfFullyStablePointsPrecedingCommitPosition(
            [], 100, 1))
    self.assertFalse(  # Not enough data points in a row.
        data_point_util.HasSeriesOfFullyStablePointsPrecedingCommitPosition([
            DataPoint.Create(pass_rate=1.0, commit_position=10),
            DataPoint.Create(pass_rate=1.0, commit_position=11),
            DataPoint.Create(pass_rate=0.4, commit_position=12),
        ], 12, 3))
    self.assertFalse(  # Not all data points fully stable.
        data_point_util.HasSeriesOfFullyStablePointsPrecedingCommitPosition([
            DataPoint.Create(pass_rate=1.0, commit_position=10),
            DataPoint.Create(pass_rate=0.99, commit_position=11),
            DataPoint.Create(pass_rate=1.0, commit_position=12),
            DataPoint.Create(pass_rate=0.4, commit_position=13),
        ], 13, 3))
    self.assertFalse(  # Preceding data points must be of the same stable type.
        data_point_util.HasSeriesOfFullyStablePointsPrecedingCommitPosition([
            DataPoint.Create(pass_rate=1.0, commit_position=10),
            DataPoint.Create(pass_rate=0.0, commit_position=11),
            DataPoint.Create(pass_rate=1.0, commit_position=12),
            DataPoint.Create(pass_rate=0.4, commit_position=13),
        ], 13, 3))
    self.assertTrue(  # All stable passing.
        data_point_util.HasSeriesOfFullyStablePointsPrecedingCommitPosition([
            DataPoint.Create(pass_rate=1.0, commit_position=10),
            DataPoint.Create(pass_rate=1.0, commit_position=11),
            DataPoint.Create(pass_rate=1.0, commit_position=12),
            DataPoint.Create(pass_rate=0.4, commit_position=13),
        ], 13, 3))
    self.assertTrue(  # All stable failing.
        data_point_util.HasSeriesOfFullyStablePointsPrecedingCommitPosition([
            DataPoint.Create(pass_rate=0.0, commit_position=10),
            DataPoint.Create(pass_rate=0.0, commit_position=11),
            DataPoint.Create(pass_rate=0.0, commit_position=12),
            DataPoint.Create(pass_rate=0.4, commit_position=13),
        ], 13, 3))
    self.assertTrue(  # Stable failing, stable passing, stable failing.
        data_point_util.HasSeriesOfFullyStablePointsPrecedingCommitPosition([
            DataPoint.Create(pass_rate=0.0, commit_position=10),
            DataPoint.Create(pass_rate=1.0, commit_position=11),
            DataPoint.Create(pass_rate=0.0, commit_position=12),
            DataPoint.Create(pass_rate=0.0, commit_position=13),
            DataPoint.Create(pass_rate=0.0, commit_position=14),
            DataPoint.Create(pass_rate=0.0, commit_position=15),
        ], 15, 3))
    self.assertTrue(
        data_point_util.HasSeriesOfFullyStablePointsPrecedingCommitPosition([
            DataPoint.Create(pass_rate=0.0, commit_position=10),
            DataPoint.Create(pass_rate=0.0, commit_position=11),
            DataPoint.Create(pass_rate=0.0, commit_position=12),
        ], 13, 3))
