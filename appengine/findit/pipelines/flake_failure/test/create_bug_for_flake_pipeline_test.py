# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import mock
import datetime
from libs import time_util

from google.appengine.ext import ndb
from gae_libs.pipeline_wrapper import pipeline_handlers
from gae_libs.pipelines import CreateInputObjectInstance
from model.flake.flake_analysis_request import FlakeAnalysisRequest
from model.flake.master_flake_analysis import MasterFlakeAnalysis
from pipelines.flake_failure.create_bug_for_flake_pipeline import (
    CreateBugForFlakePipeline)
from pipelines.flake_failure.create_bug_for_flake_pipeline import (
    CreateBugForFlakePipelineInputObject)
from services.flake_failure import issue_tracking_service

from waterfall.flake import triggering_sources
from waterfall.test.wf_testcase import WaterfallTestCase


class CreateBugForFlakePipelineTest(WaterfallTestCase):
  app_module = pipeline_handlers._APP

  @mock.patch.object(
      time_util, 'GetUTCNow', return_value=datetime.datetime(2017, 1, 1))
  @mock.patch.object(
      issue_tracking_service, 'BugAlreadyExistsForId', return_value=False)
  @mock.patch.object(
      issue_tracking_service, 'BugAlreadyExistsForLabel', return_value=False)
  @mock.patch.object(  # 123 is the bug_number.
      issue_tracking_service,
      'CreateBugForTest',
      return_value=123)
  def testCreateBugForFlakePipeline(self, create_bug_fn, label_exists_fn,
                                    id_exists_fn, _):
    master_name = 'm'
    builder_name = 'b'
    build_number = 100
    step_name = 's'
    test_name = 't'
    bug_id = 123

    # Create a flake analysis with no bug.
    analysis = MasterFlakeAnalysis.Create(master_name, builder_name,
                                          build_number, step_name, test_name)
    analysis.confidence_in_culprit = 1.0
    analysis.request_time = time_util.GetUTCNow()
    analysis.Save()

    # Create a flake analysis request with no bug.
    request = FlakeAnalysisRequest.Create(test_name, False, None)
    request.Save()

    create_bug_input = CreateInputObjectInstance(
        CreateBugForFlakePipelineInputObject,
        analysis_urlsafe_key=unicode(analysis.key.urlsafe()),
        test_location={'file': '/foo/bar',
                       'line': '1'})
    pipeline_job = CreateBugForFlakePipeline(create_bug_input)
    pipeline_job.start()
    self.execute_queued_tasks()

    self.assertTrue(create_bug_fn.called)
    self.assertTrue(label_exists_fn.called)
    self.assertTrue(id_exists_fn.called)

    self.assertEqual(analysis.bug_id, bug_id)
    self.assertEqual(request.bug_id, bug_id)
    self.assertEqual(request.bug_reported_by,
                     triggering_sources.FINDIT_PIPELINE)

  @mock.patch.object(
      time_util, 'GetUTCNow', return_value=datetime.datetime(2017, 1, 1))
  @mock.patch.object(
      issue_tracking_service, 'BugAlreadyExistsForId', return_value=True)
  def testCreateBugForFlakePipelineWhenBugIdExists(self, id_exists_fn, _):
    master_name = 'm'
    builder_name = 'b'
    build_number = 100
    step_name = 's'
    test_name = 't'

    # Create a flake analysis with no bug.
    analysis = MasterFlakeAnalysis.Create(master_name, builder_name,
                                          build_number, step_name, test_name)
    analysis.confidence_in_culprit = 1.0
    analysis.bug_id = 1
    analysis.request_time = time_util.GetUTCNow()
    analysis.Save()

    # Create a flake analysis request with no bug.
    request = FlakeAnalysisRequest.Create(test_name, False, None)
    request.bug_id = 1
    request.Save()

    create_bug_input = CreateInputObjectInstance(
        CreateBugForFlakePipelineInputObject,
        analysis_urlsafe_key=unicode(analysis.key.urlsafe()),
        test_location={'file': '/foo/bar',
                       'line': '1'})
    pipeline_job = CreateBugForFlakePipeline(create_bug_input)
    pipeline_job.start()
    self.execute_queued_tasks()

    self.assertTrue(id_exists_fn.called)
    call_args, _ = id_exists_fn.call_args
    self.assertEqual(call_args, (1,))

  @mock.patch.object(
      time_util, 'GetUTCNow', return_value=datetime.datetime(2017, 1, 1))
  @mock.patch.object(
      issue_tracking_service, 'BugAlreadyExistsForId', return_value=False)
  @mock.patch.object(
      issue_tracking_service, 'BugAlreadyExistsForLabel', return_value=True)
  def testCreateBugForFlakePipelineWhenTestLabelExists(self, label_exists_fn,
                                                       id_exists_fn, _):
    master_name = 'm'
    builder_name = 'b'
    build_number = 100
    step_name = 's'
    test_name = 't'

    # Create a flake analysis with no bug.
    analysis = MasterFlakeAnalysis.Create(master_name, builder_name,
                                          build_number, step_name, test_name)
    analysis.confidence_in_culprit = 1.0
    analysis.request_time = time_util.GetUTCNow()
    analysis.Save()

    # Create a flake analysis request with no bug.
    request = FlakeAnalysisRequest.Create(test_name, False, None)
    request.Save()

    input_obj = CreateInputObjectInstance(
        CreateBugForFlakePipelineInputObject,
        analysis_urlsafe_key=unicode(analysis.key.urlsafe()),
        test_location={'file': '/foo/bar',
                       'line': '1'})
    pipeline_job = CreateBugForFlakePipeline(input_obj)
    pipeline_job.start()
    self.execute_queued_tasks()

    self.assertTrue(id_exists_fn.called)
    self.assertTrue(label_exists_fn.called)
    call_args, _ = label_exists_fn.call_args
    self.assertEqual(call_args, (test_name,))

  @mock.patch.object(
      time_util, 'GetUTCNow', return_value=datetime.datetime(2017, 1, 1))
  @mock.patch.object(
      issue_tracking_service, 'BugAlreadyExistsForId', return_value=False)
  @mock.patch.object(
      issue_tracking_service, 'BugAlreadyExistsForLabel', return_value=False)
  @mock.patch.object(
      issue_tracking_service, 'CreateBugForTest', return_value=None)
  def testCreateBugForFlakePipelineWhenCreateBugFails(
      self, create_bug_fn, label_exists_fn, id_exists_fn, _):
    master_name = 'm'
    builder_name = 'b'
    build_number = 100
    step_name = 's'
    test_name = 't'

    # Create a flake analysis with no bug.
    analysis = MasterFlakeAnalysis.Create(master_name, builder_name,
                                          build_number, step_name, test_name)
    analysis.confidence_in_culprit = 1.0
    analysis.request_time = time_util.GetUTCNow()
    analysis.Save()

    # Create a flake analysis request with no bug.
    request = FlakeAnalysisRequest.Create(test_name, False, None)
    request.Save()

    input_obj = CreateInputObjectInstance(
        CreateBugForFlakePipelineInputObject,
        analysis_urlsafe_key=unicode(analysis.key.urlsafe()),
        test_location={'file': '/foo/bar',
                       'line': '1'})
    pipeline_job = CreateBugForFlakePipeline(input_obj)
    pipeline_job.start()
    self.execute_queued_tasks()

    self.assertTrue(label_exists_fn.called)
    self.assertTrue(id_exists_fn.called)

    self.assertTrue(create_bug_fn.called)
    call_args, _ = create_bug_fn.call_args
    expected_subject = '%s is Flaky' % test_name

    analysis_link = ('https://findit-for-me.appspot.com/waterfall/flake?key=%s'
                     % analysis.key.urlsafe())
    expected_body = ('Findit has detected a flake at test %s. Track this'
                     'analysis here:\n%s' % (test_name, analysis_link))
    self.assertEqual(call_args, (test_name, expected_subject, expected_body))

  @mock.patch.object(
      time_util, 'GetUTCNow', return_value=datetime.datetime(2017, 1, 1))
  @mock.patch.object(
      issue_tracking_service, 'BugAlreadyExistsForId', return_value=False)
  @mock.patch.object(
      issue_tracking_service, 'BugAlreadyExistsForLabel', return_value=False)
  def testCreateBugForFlakePipelineWithLowConfidence(self, label_exists_fn,
                                                     id_exists_fn, _):
    master_name = 'm'
    builder_name = 'b'
    build_number = 100
    step_name = 's'
    test_name = 't'

    # Create a flake analysis with no bug.
    analysis = MasterFlakeAnalysis.Create(master_name, builder_name,
                                          build_number, step_name, test_name)
    analysis.confidence_in_culprit = .9
    analysis.request_time = time_util.GetUTCNow()
    analysis.Save()

    # Create a flake analysis request with no bug.
    request = FlakeAnalysisRequest.Create(test_name, False, None)
    request.Save()

    input_obj = CreateInputObjectInstance(
        CreateBugForFlakePipelineInputObject,
        analysis_urlsafe_key=unicode(analysis.key.urlsafe()),
        test_location={'file': '/foo/bar',
                       'line': '1'})
    pipeline_job = CreateBugForFlakePipeline(input_obj)
    pipeline_job.start()
    self.execute_queued_tasks()

    self.assertFalse(label_exists_fn.called)
    self.assertFalse(id_exists_fn.called)

  @mock.patch.object(
      issue_tracking_service, 'BugAlreadyExistsForId', return_value=False)
  @mock.patch.object(
      issue_tracking_service, 'BugAlreadyExistsForLabel', return_value=False)
  @mock.patch.object(  # 123 is the bug_number.
      issue_tracking_service,
      'CreateBugForTest',
      return_value=123)
  def testCreateBugForFlakePipelineWhenAPreviousAttemptExists(
      self, create_bug_fn, label_exists_fn, id_exists_fn):
    master_name = 'm'
    builder_name = 'b'
    build_number = 100
    step_name = 's'
    test_name = 't'

    # Create a flake analysis with no bug.
    analysis = MasterFlakeAnalysis.Create(master_name, builder_name,
                                          build_number, step_name, test_name)
    analysis.has_attempted_filing = True
    analysis.Save()

    # Create a flake analysis request with no bug.
    request = FlakeAnalysisRequest.Create(test_name, False, None)
    request.Save()

    create_bug_input = CreateInputObjectInstance(
        CreateBugForFlakePipelineInputObject,
        analysis_urlsafe_key=unicode(analysis.key.urlsafe()),
        test_location={'file': '/foo/bar',
                       'line': '1'})
    pipeline_job = CreateBugForFlakePipeline(create_bug_input)
    pipeline_job.start()
    self.execute_queued_tasks()

    self.assertFalse(create_bug_fn.called)
    self.assertFalse(label_exists_fn.called)
    self.assertFalse(id_exists_fn.called)

  @mock.patch.object(
      time_util, 'GetUTCNow', return_value=datetime.datetime(2017, 2, 1))
  @mock.patch.object(
      issue_tracking_service, 'BugAlreadyExistsForId', return_value=False)
  @mock.patch.object(
      issue_tracking_service, 'BugAlreadyExistsForLabel', return_value=False)
  @mock.patch.object(  # 123 is the bug_number.
      issue_tracking_service,
      'CreateBugForTest',
      return_value=123)
  def testCreateBugForFlakePipelineWhenAnalysisIsStale(
      self, create_bug_fn, label_exists_fn, id_exists_fn, _):
    master_name = 'm'
    builder_name = 'b'
    build_number = 100
    step_name = 's'
    test_name = 't'

    # Create a flake analysis with no bug.
    analysis = MasterFlakeAnalysis.Create(master_name, builder_name,
                                          build_number, step_name, test_name)
    analysis.request_time = datetime.datetime(2017, 1, 1)
    analysis.confidence_in_culprit = 1.0
    analysis.Save()

    # Create a flake analysis request with no bug.
    request = FlakeAnalysisRequest.Create(test_name, False, None)
    request.Save()

    create_bug_input = CreateInputObjectInstance(
        CreateBugForFlakePipelineInputObject,
        analysis_urlsafe_key=unicode(analysis.key.urlsafe()),
        test_location={'file': '/foo/bar',
                       'line': '1'})
    pipeline_job = CreateBugForFlakePipeline(create_bug_input)
    pipeline_job.start()
    self.execute_queued_tasks()

    self.assertFalse(create_bug_fn.called)
    self.assertFalse(label_exists_fn.called)
    self.assertFalse(id_exists_fn.called)