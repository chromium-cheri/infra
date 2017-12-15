# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock
import datetime

from google.protobuf import timestamp_pb2

from bigquery import client
from bigqueryhelper import helper
from libs import analysis_status

from model.flake.flake_culprit import FlakeCulprit
from model.flake.master_flake_analysis import MasterFlakeAnalysis

try:
  from model.proto import findit_pb2
  from model.proto.compile_analysis_pb2 import CompileAnalysisCompletionEvent
  from model.proto.test_analysis_pb2 import TestAnalysisCompletionEvent
except ImportError as e:
  print '`$ make proto` will build proto files.'

from model import suspected_cl_status
from model.wf_try_job import WfTryJob
from model.wf_suspected_cl import WfSuspectedCL
from model.wf_analysis import WfAnalysis

from services import event_reporting

from waterfall.flake import triggering_sources
from waterfall.test import wf_testcase


class EventReportingTest(wf_testcase.WaterfallTestCase):

  @mock.patch.object(client, 'Client')
  def testCreateBigQueryClient(self, mock_client):
    event_reporting._CreateBigQueryClient()
    self.assertTrue(mock_client.called)

  @mock.patch.object(helper, 'send_rows')
  @mock.patch.object(event_reporting, '_CreateBigQueryClient')
  @mock.patch.object(event_reporting, 'CreateTestFlakeAnalysisCompletionEvent')
  def testReportTestFlakeAnalysisCompletionEvent(self, mock_create_proto_fn,
                                                 mock_client_fn, bq_helper_fn):
    mock_client = mock.Mock()
    mock_client_fn.return_value = mock_client

    proto = TestAnalysisCompletionEvent()
    mock_create_proto_fn.return_value = proto

    event_reporting.ReportTestFlakeAnalysisCompletionEvent(None)
    self.assertTrue(mock_create_proto_fn.called)
    self.assertTrue(mock_client_fn.called)
    self.assertTrue(bq_helper_fn.called)

  @mock.patch.object(helper, 'send_rows')
  @mock.patch.object(event_reporting, '_CreateBigQueryClient')
  @mock.patch.object(event_reporting,
                     'CreateTestFailureAnalysisCompletionEvent')
  def testReportTestFailureAnalysisCompletionEvent(
      self, mock_create_proto_fn, mock_client_fn, bq_helper_fn):
    mock_client = mock.Mock()
    mock_client_fn.return_value = mock_client

    proto = TestAnalysisCompletionEvent()
    mock_create_proto_fn.return_value = [proto]

    event_reporting.ReportTestFailureAnalysisCompletionEvent(None)
    self.assertTrue(mock_create_proto_fn.called)
    self.assertTrue(mock_client_fn.called)
    self.assertTrue(bq_helper_fn.called)

  @mock.patch.object(helper, 'send_rows')
  @mock.patch.object(event_reporting, '_CreateBigQueryClient')
  @mock.patch.object(event_reporting,
                     'CreateCompileFailureAnalysisCompletionEvent')
  def testReportCompileFailureAnalysisCompletionEvent(
      self, mock_create_proto_fn, mock_client_fn, bq_helper_fn):
    mock_client = mock.Mock()
    mock_client_fn.return_value = mock_client

    proto = CompileAnalysisCompletionEvent()
    mock_create_proto_fn.return_value = proto

    event_reporting.ReportCompileFailureAnalysisCompletionEvent(None)
    self.assertTrue(mock_create_proto_fn.called)
    self.assertTrue(mock_client_fn.called)
    self.assertTrue(bq_helper_fn.called)

  def testCreateTestFlakeAnalysisCompletionEventWithCrNotification(self):
    """Test reporting event where the Cr has been notified."""
    master = 'master'
    builder = 'builder'
    step = 'step'
    test = 'test'

    build_number = 10
    suspected_build_number = 5

    repo = 'chromium'
    revision = 'revision'
    culprit_commit_position = 2
    culprit = FlakeCulprit.Create(repo, revision, culprit_commit_position)

    suspect_1 = FlakeCulprit.Create(repo, revision, culprit_commit_position - 1)
    suspect_1.put()
    suspect_2 = FlakeCulprit.Create(repo, revision, culprit_commit_position)
    suspect_2.put()
    suspect_3 = FlakeCulprit.Create(repo, revision, culprit_commit_position + 1)
    suspect_3.put()

    analysis = MasterFlakeAnalysis.Create(master, builder, build_number, step,
                                          test)
    analysis.suspected_flake_build_number = 5
    analysis.start_time = datetime.datetime(2017, 1, 1)
    analysis.end_time = datetime.datetime(2017, 1, 2)
    analysis.culprit_urlsafe_key = culprit.key.urlsafe()
    culprit.cr_notification_status = analysis_status.COMPLETED
    culprit.put()
    analysis.confidence_in_culprit = 1.0
    analysis.suspect_urlsafe_keys = [
        suspect_1.key.urlsafe(),
        suspect_2.key.urlsafe(),
        suspect_3.key.urlsafe()
    ]
    analysis.put()

    event = event_reporting.CreateTestFlakeAnalysisCompletionEvent(analysis)
    self.assertEqual(event.bucket_name, 'master.' + master)
    self.assertEqual(event.builder_name, builder)
    self.assertEqual(event.step_name, step)

    start = timestamp_pb2.Timestamp()
    start.FromDatetime(analysis.start_time)
    self.assertEqual(event.timestamp.started, start)

    complete = timestamp_pb2.Timestamp()
    complete.FromDatetime(analysis.end_time)
    self.assertEqual(event.timestamp.completed, complete)

    self.assertEqual(event.detected_build_id, str(build_number))
    self.assertEqual(event.culprit_build_id, str(suspected_build_number))

    self.assertEqual(
        str(event.suspects),
        '[host: "chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "revision"\nconfidence: 1.0\n, host: '
        '"chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "revision"\nconfidence: 1.0\n, host: '
        '"chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "revision"\nconfidence: 1.0\n]')
    self.assertEqual(
        str(event.culprit),
        'host: "chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "revision"\nconfidence: 1.0\n')

    self.assertEqual(event.outcome, findit_pb2.CULPRIT)
    self.assertEqual(event.actions, [findit_pb2.CL_COMMENTED])

  def testCreateTestFlakeAnalysisCompletionEventWithBugCreation(self):
    """Test reporting event where the Cr has been notified."""
    master = 'master'
    builder = 'builder'
    step = 'step'
    test = 'test'

    build_number = 10
    suspected_build_number = 5

    repo = 'chromium'
    revision = 'revision'
    culprit_commit_position = 2
    culprit = FlakeCulprit.Create(repo, revision, culprit_commit_position)

    suspect_1 = FlakeCulprit.Create(repo, revision, culprit_commit_position - 1)
    suspect_1.put()
    suspect_2 = FlakeCulprit.Create(repo, revision, culprit_commit_position)
    suspect_2.put()
    suspect_3 = FlakeCulprit.Create(repo, revision, culprit_commit_position + 1)
    suspect_3.put()

    analysis = MasterFlakeAnalysis.Create(master, builder, build_number, step,
                                          test)
    analysis.suspected_flake_build_number = 5
    analysis.start_time = datetime.datetime(2017, 1, 1)
    analysis.end_time = datetime.datetime(2017, 1, 2)
    analysis.culprit_urlsafe_key = culprit.key.urlsafe()
    culprit.put()
    analysis.confidence_in_culprit = 1.0
    analysis.suspect_urlsafe_keys = [
        suspect_1.key.urlsafe(),
        suspect_2.key.urlsafe(),
        suspect_3.key.urlsafe()
    ]
    analysis.bug_id = 1
    analysis.bug_reported_by = triggering_sources.FINDIT_PIPELINE
    analysis.put()

    event = event_reporting.CreateTestFlakeAnalysisCompletionEvent(analysis)
    self.assertEqual(event.bucket_name, 'master.' + master)
    self.assertEqual(event.builder_name, builder)
    self.assertEqual(event.step_name, step)

    start = timestamp_pb2.Timestamp()
    start.FromDatetime(analysis.start_time)
    self.assertEqual(event.timestamp.started, start)
    complete = timestamp_pb2.Timestamp()
    complete.FromDatetime(analysis.end_time)
    self.assertEqual(event.timestamp.completed, complete)

    self.assertEqual(event.detected_build_id, str(build_number))
    self.assertEqual(event.culprit_build_id, str(suspected_build_number))

    self.assertEqual(
        str(event.suspects),
        '[host: "chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "revision"\nconfidence: 1.0\n, host: '
        '"chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "revision"\nconfidence: 1.0\n, host: '
        '"chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "revision"\nconfidence: 1.0\n]')
    self.assertEqual(
        str(event.culprit),
        'host: "chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "revision"\nconfidence: 1.0\n')

    self.assertEqual(event.outcome, findit_pb2.CULPRIT)
    self.assertEqual(event.actions, [findit_pb2.BUG_CREATED])

  def testCreateTestFlakeAnalysisCompletionEventWithBugComment(self):
    """Test reporting event where the Cr has been notified."""
    master = 'master'
    builder = 'builder'
    step = 'step'
    test = 'test'

    build_number = 10
    suspected_build_number = 5

    repo = 'chromium'
    revision = 'revision'
    culprit_commit_position = 2
    culprit = FlakeCulprit.Create(repo, revision, culprit_commit_position)

    suspect_1 = FlakeCulprit.Create(repo, revision, culprit_commit_position - 1)
    suspect_1.put()
    suspect_2 = FlakeCulprit.Create(repo, revision, culprit_commit_position)
    suspect_2.put()
    suspect_3 = FlakeCulprit.Create(repo, revision, culprit_commit_position + 1)
    suspect_3.put()

    analysis = MasterFlakeAnalysis.Create(master, builder, build_number, step,
                                          test)
    analysis.suspected_flake_build_number = 5
    analysis.start_time = datetime.datetime(2017, 1, 1)
    analysis.end_time = datetime.datetime(2017, 1, 2)
    analysis.culprit_urlsafe_key = culprit.key.urlsafe()
    culprit.put()
    analysis.confidence_in_culprit = 1.0
    analysis.suspect_urlsafe_keys = [
        suspect_1.key.urlsafe(),
        suspect_2.key.urlsafe(),
        suspect_3.key.urlsafe()
    ]
    analysis.bug_id = 1
    analysis.bug_reported_by = triggering_sources.FINDIT_API
    analysis.put()

    event = event_reporting.CreateTestFlakeAnalysisCompletionEvent(analysis)
    self.assertEqual(event.bucket_name, 'master.' + master)
    self.assertEqual(event.builder_name, builder)
    self.assertEqual(event.step_name, step)

    start = timestamp_pb2.Timestamp()
    start.FromDatetime(analysis.start_time)
    self.assertEqual(event.timestamp.started, start)
    complete = timestamp_pb2.Timestamp()
    complete.FromDatetime(analysis.end_time)
    self.assertEqual(event.timestamp.completed, complete)

    self.assertEqual(event.detected_build_id, str(build_number))
    self.assertEqual(event.culprit_build_id, str(suspected_build_number))

    self.assertEqual(
        str(event.suspects),
        '[host: "chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "revision"\nconfidence: 1.0\n, host: '
        '"chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "revision"\nconfidence: 1.0\n, host: '
        '"chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "revision"\nconfidence: 1.0\n]')
    self.assertEqual(
        str(event.culprit),
        'host: "chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "revision"\nconfidence: 1.0\n')

    self.assertEqual(event.outcome, findit_pb2.CULPRIT)
    self.assertEqual(event.actions, [findit_pb2.BUG_COMMENTED])

  def testCreateTestFlakeAnalysisCompletionEventWithSuspects(self):
    """Test reporting event where the Cr has been notified."""
    master = 'master'
    builder = 'builder'
    step = 'step'
    test = 'test'

    build_number = 10
    suspected_build_number = 5

    repo = 'chromium'
    revision = 'revision'
    culprit_commit_position = 2
    suspect_1 = FlakeCulprit.Create(repo, revision, culprit_commit_position - 1)
    suspect_1.put()
    suspect_2 = FlakeCulprit.Create(repo, revision, culprit_commit_position)
    suspect_2.put()
    suspect_3 = FlakeCulprit.Create(repo, revision, culprit_commit_position + 1)
    suspect_3.put()

    analysis = MasterFlakeAnalysis.Create(master, builder, build_number, step,
                                          test)
    analysis.suspected_flake_build_number = 5
    analysis.start_time = datetime.datetime(2017, 1, 1)
    analysis.end_time = datetime.datetime(2017, 1, 2)
    analysis.confidence_in_culprit = 1.0
    analysis.suspect_urlsafe_keys = [
        suspect_1.key.urlsafe(),
        suspect_2.key.urlsafe(),
        suspect_3.key.urlsafe()
    ]
    analysis.put()

    event = event_reporting.CreateTestFlakeAnalysisCompletionEvent(analysis)
    self.assertEqual(event.bucket_name, 'master.' + master)
    self.assertEqual(event.builder_name, builder)
    self.assertEqual(event.step_name, step)

    start = timestamp_pb2.Timestamp()
    start.FromDatetime(analysis.start_time)
    self.assertEqual(event.timestamp.started, start)
    complete = timestamp_pb2.Timestamp()
    complete.FromDatetime(analysis.end_time)
    self.assertEqual(event.timestamp.completed, complete)

    self.assertEqual(event.detected_build_id, str(build_number))
    self.assertEqual(event.culprit_build_id, str(suspected_build_number))

    self.assertEqual(
        str(event.suspects),
        '[host: "chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "revision"\nconfidence: 1.0\n, host: '
        '"chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "revision"\nconfidence: 1.0\n, host: '
        '"chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "revision"\nconfidence: 1.0\n]')

    self.assertEqual(event.outcome, findit_pb2.SUSPECT)

  def testCreateTestFlakeAnalysisCompletionEventWithNoSuspects(self):
    """Test reporting event where the Cr has been notified."""
    master = 'master'
    builder = 'builder'
    step = 'step'
    test = 'test'

    build_number = 10
    suspected_build_number = 5

    analysis = MasterFlakeAnalysis.Create(master, builder, build_number, step,
                                          test)
    analysis.suspected_flake_build_number = 5
    analysis.start_time = datetime.datetime(2017, 1, 1)
    analysis.end_time = datetime.datetime(2017, 1, 2)
    analysis.put()

    event = event_reporting.CreateTestFlakeAnalysisCompletionEvent(analysis)
    self.assertEqual(event.bucket_name, 'master.' + master)
    self.assertEqual(event.builder_name, builder)
    self.assertEqual(event.step_name, step)

    start = timestamp_pb2.Timestamp()
    start.FromDatetime(analysis.start_time)
    self.assertEqual(event.timestamp.started, start)
    complete = timestamp_pb2.Timestamp()
    complete.FromDatetime(analysis.end_time)
    self.assertEqual(event.timestamp.completed, complete)

    self.assertEqual(event.detected_build_id, str(build_number))
    self.assertEqual(event.culprit_build_id, str(suspected_build_number))

    self.assertEqual(event.outcome, findit_pb2.REPRODUCIBLE)

  def testCreateTestFlakeAnalysisCompletionEventWithNoRegressionRange(self):
    """Test reporting event where the Cr has been notified."""
    master = 'master'
    builder = 'builder'
    step = 'step'
    test = 'test'

    build_number = 10

    analysis = MasterFlakeAnalysis.Create(master, builder, build_number, step,
                                          test)
    analysis.start_time = datetime.datetime(2017, 1, 1)
    analysis.end_time = datetime.datetime(2017, 1, 2)
    analysis.put()

    event = event_reporting.CreateTestFlakeAnalysisCompletionEvent(analysis)
    self.assertEqual(event.bucket_name, 'master.' + master)
    self.assertEqual(event.builder_name, builder)
    self.assertEqual(event.step_name, step)

    start = timestamp_pb2.Timestamp()
    start.FromDatetime(analysis.start_time)
    self.assertEqual(event.timestamp.started, start)
    complete = timestamp_pb2.Timestamp()
    complete.FromDatetime(analysis.end_time)
    self.assertEqual(event.timestamp.completed, complete)

    self.assertEqual(event.detected_build_id, str(build_number))

    self.assertEqual(event.outcome, findit_pb2.NOT_REPRODUCIBLE)

  def testCreateTestFailureAnalysisCompletionEvent(self):
    master = 'm'
    builder = 'b'
    build_number = 10
    step = 'step'
    test = 'test'

    suspected_build_number = 1

    failure_info = {
        'failed': True,
        'master_name': 'm',
        'builder_name': 'b',
        'build_number': 2,
        'chromium_revision': None,
        'builds': {
            2: {
                'blame_list': [],
                'chromium_revision': None
            }
        },
        'failed_steps': {
            step: {
                'current_failure': 2,
                'first_failure': suspected_build_number,
                'last_pass': 0,
                'tests': {
                    test: {
                        'current_failure': 2,
                        'first_failure': suspected_build_number,
                        'last_pass': 1,
                        'base_test_name': 'Unittest2.Subtest1'
                    }
                }
            }
        }
    }
    repo_name = 'chromium'
    revision = 'rev1'
    commit_position = 1

    try_job = WfTryJob.Create(master, builder, build_number)
    try_job.test_results = {
        'culprit': {
            'repo_name': repo_name,
            'revision': revision,
            'commit_position': commit_position,
            'url': 'https://codereview.chromium.org/123',
            'status': suspected_cl_status.CORRECT
        }
    }
    try_job.put()

    culprit_cl = WfSuspectedCL.Create(repo_name, revision, commit_position)
    culprit_cl.revert_submission_status = analysis_status.COMPLETED
    culprit_cl.put()

    analysis = WfAnalysis.Create(master, builder, build_number)
    analysis.start_time = datetime.datetime(2017, 1, 1)
    analysis.end_time = datetime.datetime(2017, 1, 2)
    analysis.failure_info = failure_info
    analysis.suspected_cls = [{
        'repo_name': repo_name,
        'revision': revision,
        'commit_position': commit_position,
        'url': 'https://codereview.chromium.org/123',
        'status': suspected_cl_status.CORRECT
    }]
    analysis.put()

    event = event_reporting.CreateTestFailureAnalysisCompletionEvent(analysis)[
        0]
    self.assertEqual(event.bucket_name, 'master.' + master)
    self.assertEqual(event.builder_name, builder)
    self.assertEqual(event.step_name, step)

    start = timestamp_pb2.Timestamp()
    start.FromDatetime(analysis.start_time)
    self.assertEqual(event.timestamp.started, start)

    complete = timestamp_pb2.Timestamp()
    complete.FromDatetime(analysis.end_time)
    self.assertEqual(event.timestamp.completed, complete)

    self.assertEqual(event.detected_build_id, str(build_number))
    self.assertEqual(event.culprit_build_id, str(suspected_build_number))

    self.assertEqual(
        str(event.suspects),
        '[host: "chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "rev1"\nconfidence: 1.0\n]')
    self.assertEqual(
        str(event.culprit),
        'host: "chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "rev1"\nconfidence: 1.0\n')

    self.assertEqual(event.outcome, findit_pb2.CULPRIT)
    self.assertEqual(event.actions, [findit_pb2.REVERT_SUBMITTED])

  def testCreateTestFailureAnalysisCompletionEventCreatedNotSubmitted(self):
    master = 'm'
    builder = 'b'
    build_number = 10
    step = 'step'
    test = 'test'

    suspected_build_number = 1

    failure_info = {
        'failed': True,
        'master_name': 'm',
        'builder_name': 'b',
        'build_number': 2,
        'chromium_revision': None,
        'builds': {
            2: {
                'blame_list': [],
                'chromium_revision': None
            }
        },
        'failed_steps': {
            step: {
                'current_failure': 2,
                'first_failure': suspected_build_number,
                'last_pass': 0,
                'tests': {
                    test: {
                        'current_failure': 2,
                        'first_failure': suspected_build_number,
                        'last_pass': 1,
                        'base_test_name': 'Unittest2.Subtest1'
                    }
                }
            }
        }
    }
    repo_name = 'chromium'
    revision = 'rev1'
    commit_position = 1

    try_job = WfTryJob.Create(master, builder, build_number)
    try_job.test_results = {
        'culprit': {
            'repo_name': repo_name,
            'revision': revision,
            'commit_position': commit_position,
            'url': 'https://codereview.chromium.org/123',
            'status': suspected_cl_status.CORRECT
        }
    }
    try_job.put()

    culprit_cl = WfSuspectedCL.Create(repo_name, revision, commit_position)
    culprit_cl.revert_status = analysis_status.COMPLETED
    culprit_cl.put()

    analysis = WfAnalysis.Create(master, builder, build_number)
    analysis.start_time = datetime.datetime(2017, 1, 1)
    analysis.end_time = datetime.datetime(2017, 1, 2)
    analysis.failure_info = failure_info
    analysis.suspected_cls = [{
        'repo_name': repo_name,
        'revision': revision,
        'commit_position': commit_position,
        'url': 'https://codereview.chromium.org/123',
        'status': suspected_cl_status.CORRECT
    }]
    analysis.put()

    event = event_reporting.CreateTestFailureAnalysisCompletionEvent(analysis)[
        0]
    self.assertEqual(event.bucket_name, 'master.' + master)
    self.assertEqual(event.builder_name, builder)
    self.assertEqual(event.step_name, step)

    start = timestamp_pb2.Timestamp()
    start.FromDatetime(analysis.start_time)
    self.assertEqual(event.timestamp.started, start)

    complete = timestamp_pb2.Timestamp()
    complete.FromDatetime(analysis.end_time)
    self.assertEqual(event.timestamp.completed, complete)

    self.assertEqual(event.detected_build_id, str(build_number))
    self.assertEqual(event.culprit_build_id, str(suspected_build_number))

    self.assertEqual(
        str(event.suspects),
        '[host: "chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "rev1"\nconfidence: 1.0\n]')
    self.assertEqual(
        str(event.culprit),
        'host: "chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "rev1"\nconfidence: 1.0\n')

    self.assertEqual(event.outcome, findit_pb2.CULPRIT)
    self.assertEqual(event.actions, [findit_pb2.REVERT_CREATED])

  def testCreateTestFailureAnalysisCompletionEventClComment(self):
    master = 'm'
    builder = 'b'
    build_number = 10
    step = 'step'
    test = 'test'

    suspected_build_number = 1

    failure_info = {
        'failed': True,
        'master_name': 'm',
        'builder_name': 'b',
        'build_number': 2,
        'chromium_revision': None,
        'builds': {
            2: {
                'blame_list': [],
                'chromium_revision': None
            }
        },
        'failed_steps': {
            step: {
                'current_failure': 2,
                'first_failure': suspected_build_number,
                'last_pass': 0,
                'tests': {
                    test: {
                        'current_failure': 2,
                        'first_failure': suspected_build_number,
                        'last_pass': 1,
                        'base_test_name': 'Unittest2.Subtest1'
                    }
                }
            }
        }
    }
    repo_name = 'chromium'
    revision = 'rev1'
    commit_position = 1

    try_job = WfTryJob.Create(master, builder, build_number)
    try_job.test_results = {
        'culprit': {
            'repo_name': repo_name,
            'revision': revision,
            'commit_position': commit_position,
            'url': 'https://codereview.chromium.org/123',
            'status': suspected_cl_status.CORRECT
        }
    }
    try_job.put()

    culprit_cl = WfSuspectedCL.Create(repo_name, revision, commit_position)
    culprit_cl.cr_notification_status = analysis_status.COMPLETED
    culprit_cl.put()

    analysis = WfAnalysis.Create(master, builder, build_number)
    analysis.start_time = datetime.datetime(2017, 1, 1)
    analysis.end_time = datetime.datetime(2017, 1, 2)
    analysis.failure_info = failure_info
    analysis.suspected_cls = [{
        'repo_name': repo_name,
        'revision': revision,
        'commit_position': commit_position,
        'url': 'https://codereview.chromium.org/123',
        'status': suspected_cl_status.CORRECT
    }]
    analysis.put()

    event = event_reporting.CreateTestFailureAnalysisCompletionEvent(analysis)[
        0]
    self.assertEqual(event.bucket_name, 'master.' + master)
    self.assertEqual(event.builder_name, builder)
    self.assertEqual(event.step_name, step)

    start = timestamp_pb2.Timestamp()
    start.FromDatetime(analysis.start_time)
    self.assertEqual(event.timestamp.started, start)

    complete = timestamp_pb2.Timestamp()
    complete.FromDatetime(analysis.end_time)
    self.assertEqual(event.timestamp.completed, complete)

    self.assertEqual(event.detected_build_id, str(build_number))
    self.assertEqual(event.culprit_build_id, str(suspected_build_number))

    self.assertEqual(
        str(event.suspects),
        '[host: "chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "rev1"\nconfidence: 1.0\n]')
    self.assertEqual(
        str(event.culprit),
        'host: "chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "rev1"\nconfidence: 1.0\n')

    self.assertEqual(event.outcome, findit_pb2.CULPRIT)
    self.assertEqual(event.actions, [findit_pb2.CL_COMMENTED])

  def testCreateTestFailureAnalysisCompletionEventNoCulprit(self):
    master = 'm'
    builder = 'b'
    build_number = 10
    step = 'step'
    test = 'test'

    suspected_build_number = 1

    failure_info = {
        'failed': True,
        'master_name': 'm',
        'builder_name': 'b',
        'build_number': 2,
        'chromium_revision': None,
        'builds': {
            2: {
                'blame_list': [],
                'chromium_revision': None
            }
        },
        'failed_steps': {
            step: {
                'current_failure': 2,
                'first_failure': suspected_build_number,
                'last_pass': 0,
                'tests': {
                    test: {
                        'current_failure': 2,
                        'first_failure': suspected_build_number,
                        'last_pass': 1,
                        'base_test_name': 'Unittest2.Subtest1'
                    }
                }
            }
        }
    }
    repo_name = 'chromium'
    revision = 'rev1'
    commit_position = 1

    try_job = WfTryJob.Create(master, builder, build_number)
    try_job.test_results = {}
    try_job.put()

    analysis = WfAnalysis.Create(master, builder, build_number)
    analysis.start_time = datetime.datetime(2017, 1, 1)
    analysis.end_time = datetime.datetime(2017, 1, 2)
    analysis.failure_info = failure_info
    analysis.suspected_cls = [{
        'repo_name': repo_name,
        'revision': revision,
        'commit_position': commit_position,
        'url': 'https://codereview.chromium.org/123'
    }]
    analysis.put()

    event = event_reporting.CreateTestFailureAnalysisCompletionEvent(analysis)[
        0]
    self.assertEqual(event.bucket_name, 'master.' + master)
    self.assertEqual(event.builder_name, builder)
    self.assertEqual(event.step_name, step)

    start = timestamp_pb2.Timestamp()
    start.FromDatetime(analysis.start_time)
    self.assertEqual(event.timestamp.started, start)

    complete = timestamp_pb2.Timestamp()
    complete.FromDatetime(analysis.end_time)
    self.assertEqual(event.timestamp.completed, complete)

    self.assertEqual(event.detected_build_id, str(build_number))
    self.assertEqual(event.culprit_build_id, str(suspected_build_number))

    self.assertEqual(
        str(event.suspects),
        '[host: "chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "rev1"\nconfidence: 1.0\n]')

    self.assertEqual(event.outcome, findit_pb2.SUSPECT)
    self.assertEqual(event.actions, [])

  def testCreateTestFailureAnalysisCompletionEventNoSuspects(self):
    master = 'm'
    builder = 'b'
    build_number = 10
    step = 'step'
    test = 'test'

    suspected_build_number = 1

    failure_info = {
        'failed': True,
        'master_name': 'm',
        'builder_name': 'b',
        'build_number': 2,
        'chromium_revision': None,
        'builds': {
            2: {
                'blame_list': [],
                'chromium_revision': None
            }
        },
        'failed_steps': {
            step: {
                'current_failure': 2,
                'first_failure': suspected_build_number,
                'last_pass': 0,
                'tests': {
                    test: {
                        'current_failure': 2,
                        'first_failure': suspected_build_number,
                        'last_pass': 1,
                        'base_test_name': 'Unittest2.Subtest1'
                    }
                }
            }
        }
    }

    try_job = WfTryJob.Create(master, builder, build_number)
    try_job.test_results = {}
    try_job.put()

    analysis = WfAnalysis.Create(master, builder, build_number)
    analysis.start_time = datetime.datetime(2017, 1, 1)
    analysis.end_time = datetime.datetime(2017, 1, 2)
    analysis.failure_info = failure_info
    analysis.put()

    event = event_reporting.CreateTestFailureAnalysisCompletionEvent(analysis)[
        0]
    self.assertEqual(event.bucket_name, 'master.' + master)
    self.assertEqual(event.builder_name, builder)
    self.assertEqual(event.step_name, step)

    start = timestamp_pb2.Timestamp()
    start.FromDatetime(analysis.start_time)
    self.assertEqual(event.timestamp.started, start)

    complete = timestamp_pb2.Timestamp()
    complete.FromDatetime(analysis.end_time)
    self.assertEqual(event.timestamp.completed, complete)

    self.assertEqual(event.detected_build_id, str(build_number))
    self.assertEqual(event.culprit_build_id, str(suspected_build_number))

    self.assertEqual(event.outcome, findit_pb2.REPRODUCIBLE)

  def testCreateTestFailureAnalysisCompletionEventNoRegressionRange(self):
    master = 'm'
    builder = 'b'
    build_number = 10
    step = 'step'

    suspected_build_number = 1

    failure_info = {
        'failed': True,
        'master_name': 'm',
        'builder_name': 'b',
        'build_number': 2,
        'chromium_revision': None,
        'builds': {
            2: {
                'blame_list': [],
                'chromium_revision': None
            }
        },
        'failed_steps': {
            step: {
                'current_failure': 2,
                'first_failure': suspected_build_number,
                'last_pass': 0,
                'tests': {}
            }
        }
    }

    try_job = WfTryJob.Create(master, builder, build_number)
    try_job.test_results = {}
    try_job.put()

    analysis = WfAnalysis.Create(master, builder, build_number)
    analysis.start_time = datetime.datetime(2017, 1, 1)
    analysis.end_time = datetime.datetime(2017, 1, 2)
    analysis.failure_info = failure_info
    analysis.put()

  def testCreateCompileFailureAnalysisCompletionEvent(self):
    master = 'm'
    builder = 'b'
    build_number = 10
    step = 'compile'

    suspected_build_number = 1

    failure_info = {
        'failed_steps': {
            'compile': {
                'current_failure': 2,
                'first_failure': suspected_build_number,
            }
        }
    }
    signals_json = {
        'compile': {
            'files': {
                'a/b/c.cc': [307],
                'a/b/d.cc': [123],
            },
            'keywords': {},
            'failed_output_nodes': [
                'obj/a/b/test.c.o',
                'obj/a/b/test.d.o',
            ],
            'failed_edges': [{
                'rule': 'CXX',
                'output_nodes': ['obj/a/b/test.c.o'],
                'dependencies': ["a/b/c.cc", "new/c.cc"]
            }, {
                'rule': 'LINK',
                'output_nodes': ['obj/a/b/test.d.o'],
                'dependencies': []
            }]
        }
    }
    repo_name = 'chromium'
    revision = 'rev1'
    commit_position = 1

    try_job = WfTryJob.Create(master, builder, build_number)
    try_job.compile_results = {
        'culprit': {
            'repo_name': repo_name,
            'revision': revision,
            'commit_position': commit_position,
            'url': 'https://codereview.chromium.org/123',
            'status': suspected_cl_status.CORRECT
        }
    }
    try_job.put()

    culprit_cl = WfSuspectedCL.Create(repo_name, revision, commit_position)
    culprit_cl.revert_submission_status = analysis_status.COMPLETED
    culprit_cl.put()

    analysis = WfAnalysis.Create(master, builder, build_number)
    analysis.start_time = datetime.datetime(2017, 1, 1)
    analysis.end_time = datetime.datetime(2017, 1, 2)
    analysis.failure_info = failure_info
    analysis.signals = signals_json
    analysis.suspected_cls = [{
        'repo_name': repo_name,
        'revision': revision,
        'commit_position': commit_position,
        'url': 'https://codereview.chromium.org/123',
        'status': suspected_cl_status.CORRECT
    }]
    analysis.put()

    event = event_reporting.CreateCompileFailureAnalysisCompletionEvent(
        analysis)

    self.assertEqual(event.bucket_name, 'master.' + master)
    self.assertEqual(event.builder_name, builder)
    self.assertEqual(event.step_name, step)

    start = timestamp_pb2.Timestamp()
    start.FromDatetime(analysis.start_time)
    self.assertEqual(event.timestamp.started, start)

    complete = timestamp_pb2.Timestamp()
    complete.FromDatetime(analysis.end_time)
    self.assertEqual(event.timestamp.completed, complete)

    self.assertEqual(event.detected_build_id, str(build_number))
    self.assertEqual(event.culprit_build_id, str(suspected_build_number))

    self.assertEqual(
        str(event.suspects),
        '[host: "chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "rev1"\nconfidence: 1.0\n]')
    self.assertEqual(
        str(event.culprit),
        'host: "chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "rev1"\nconfidence: 1.0\n')

    self.assertEqual(event.outcome, findit_pb2.CULPRIT)
    self.assertEqual(event.actions, [findit_pb2.REVERT_SUBMITTED])

    self.assertEqual(event.failed_build_rules, ['CXX', 'LINK'])

  def testCreateCompileFailureAnalysisCompletionEventNoCulprit(self):
    master = 'm'
    builder = 'b'
    build_number = 10
    step = 'compile'

    suspected_build_number = 1

    failure_info = {
        'failed_steps': {
            'compile': {
                'current_failure': 2,
                'first_failure': suspected_build_number,
            }
        }
    }
    signals_json = {
        'compile': {
            'files': {
                'a/b/c.cc': [307],
                'a/b/d.cc': [123],
            },
            'keywords': {},
            'failed_output_nodes': [
                'obj/a/b/test.c.o',
                'obj/a/b/test.d.o',
            ],
            'failed_edges': [{
                'rule': 'CXX',
                'output_nodes': ['obj/a/b/test.c.o'],
                'dependencies': ["a/b/c.cc", "new/c.cc"]
            }, {
                'rule': 'LINK',
                'output_nodes': ['obj/a/b/test.d.o'],
                'dependencies': []
            }]
        }
    }
    repo_name = 'chromium'
    revision = 'rev1'
    commit_position = 1

    try_job = WfTryJob.Create(master, builder, build_number)
    try_job.compile_results = {}
    try_job.put()

    culprit_cl = WfSuspectedCL.Create(repo_name, revision, commit_position)
    culprit_cl.revert_submission_status = analysis_status.COMPLETED
    culprit_cl.put()

    analysis = WfAnalysis.Create(master, builder, build_number)
    analysis.start_time = datetime.datetime(2017, 1, 1)
    analysis.end_time = datetime.datetime(2017, 1, 2)
    analysis.failure_info = failure_info
    analysis.signals = signals_json
    analysis.suspected_cls = [{
        'repo_name': repo_name,
        'revision': revision,
        'commit_position': commit_position,
        'url': 'https://codereview.chromium.org/123',
        'status': suspected_cl_status.CORRECT
    }]
    analysis.put()

    event = event_reporting.CreateCompileFailureAnalysisCompletionEvent(
        analysis)

    self.assertEqual(event.bucket_name, 'master.' + master)
    self.assertEqual(event.builder_name, builder)
    self.assertEqual(event.step_name, step)

    start = timestamp_pb2.Timestamp()
    start.FromDatetime(analysis.start_time)
    self.assertEqual(event.timestamp.started, start)

    complete = timestamp_pb2.Timestamp()
    complete.FromDatetime(analysis.end_time)
    self.assertEqual(event.timestamp.completed, complete)

    self.assertEqual(event.detected_build_id, str(build_number))
    self.assertEqual(event.culprit_build_id, str(suspected_build_number))

    self.assertEqual(
        str(event.suspects),
        '[host: "chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "rev1"\nconfidence: 1.0\n]')

    self.assertEqual(event.outcome, findit_pb2.SUSPECT)
    self.assertEqual(event.actions, [])

    self.assertEqual(event.failed_build_rules, ['CXX', 'LINK'])

  def testCreateCompileFailureAnalysisCompletionEventNoSuspect(self):
    master = 'm'
    builder = 'b'
    build_number = 10
    step = 'compile'

    suspected_build_number = 1

    failure_info = {
        'failed_steps': {
            'compile': {
                'current_failure': 2,
                'first_failure': suspected_build_number,
            }
        }
    }
    signals_json = {
        'compile': {
            'files': {
                'a/b/c.cc': [307],
                'a/b/d.cc': [123],
            },
            'keywords': {},
            'failed_output_nodes': [
                'obj/a/b/test.c.o',
                'obj/a/b/test.d.o',
            ],
            'failed_edges': [{
                'rule': 'CXX',
                'output_nodes': ['obj/a/b/test.c.o'],
                'dependencies': ["a/b/c.cc", "new/c.cc"]
            }, {
                'rule': 'LINK',
                'output_nodes': ['obj/a/b/test.d.o'],
                'dependencies': []
            }]
        }
    }
    repo_name = 'chromium'
    revision = 'rev1'
    commit_position = 1

    try_job = WfTryJob.Create(master, builder, build_number)
    try_job.compile_results = {}
    try_job.put()

    culprit_cl = WfSuspectedCL.Create(repo_name, revision, commit_position)
    culprit_cl.revert_submission_status = analysis_status.COMPLETED
    culprit_cl.put()

    analysis = WfAnalysis.Create(master, builder, build_number)
    analysis.start_time = datetime.datetime(2017, 1, 1)
    analysis.end_time = datetime.datetime(2017, 1, 2)
    analysis.failure_info = failure_info
    analysis.signals = signals_json
    analysis.suspected_cls = []
    analysis.put()

    event = event_reporting.CreateCompileFailureAnalysisCompletionEvent(
        analysis)

    self.assertEqual(event.bucket_name, 'master.' + master)
    self.assertEqual(event.builder_name, builder)
    self.assertEqual(event.step_name, step)

    start = timestamp_pb2.Timestamp()
    start.FromDatetime(analysis.start_time)
    self.assertEqual(event.timestamp.started, start)

    complete = timestamp_pb2.Timestamp()
    complete.FromDatetime(analysis.end_time)
    self.assertEqual(event.timestamp.completed, complete)

    self.assertEqual(event.detected_build_id, str(build_number))
    self.assertEqual(event.culprit_build_id, str(suspected_build_number))

    self.assertEqual(list(event.suspects), [])

    self.assertEqual(event.outcome, findit_pb2.REPRODUCIBLE)
    self.assertEqual(event.actions, [])

    self.assertEqual(event.failed_build_rules, ['CXX', 'LINK'])

  def testCreateCompileFailureAnalysisCompletionEventRevertCreated(self):
    master = 'm'
    builder = 'b'
    build_number = 10
    step = 'compile'

    suspected_build_number = 1

    failure_info = {
        'failed_steps': {
            'compile': {
                'current_failure': 2,
                'first_failure': suspected_build_number,
            }
        }
    }
    signals_json = {
        'compile': {
            'files': {
                'a/b/c.cc': [307],
                'a/b/d.cc': [123],
            },
            'keywords': {},
            'failed_output_nodes': [
                'obj/a/b/test.c.o',
                'obj/a/b/test.d.o',
            ],
            'failed_edges': [{
                'rule': 'CXX',
                'output_nodes': ['obj/a/b/test.c.o'],
                'dependencies': ["a/b/c.cc", "new/c.cc"]
            }, {
                'rule': 'LINK',
                'output_nodes': ['obj/a/b/test.d.o'],
                'dependencies': []
            }]
        }
    }
    repo_name = 'chromium'
    revision = 'rev1'
    commit_position = 1

    try_job = WfTryJob.Create(master, builder, build_number)
    try_job.compile_results = {
        'culprit': {
            'repo_name': repo_name,
            'revision': revision,
            'commit_position': commit_position,
            'url': 'https://codereview.chromium.org/123',
            'status': suspected_cl_status.CORRECT
        }
    }
    try_job.put()

    culprit_cl = WfSuspectedCL.Create(repo_name, revision, commit_position)
    culprit_cl.revert_status = analysis_status.COMPLETED
    culprit_cl.put()

    analysis = WfAnalysis.Create(master, builder, build_number)
    analysis.start_time = datetime.datetime(2017, 1, 1)
    analysis.end_time = datetime.datetime(2017, 1, 2)
    analysis.failure_info = failure_info
    analysis.signals = signals_json
    analysis.suspected_cls = [{
        'repo_name': repo_name,
        'revision': revision,
        'commit_position': commit_position,
        'url': 'https://codereview.chromium.org/123',
        'status': suspected_cl_status.CORRECT
    }]
    analysis.put()

    event = event_reporting.CreateCompileFailureAnalysisCompletionEvent(
        analysis)

    self.assertEqual(event.bucket_name, 'master.' + master)
    self.assertEqual(event.builder_name, builder)
    self.assertEqual(event.step_name, step)

    start = timestamp_pb2.Timestamp()
    start.FromDatetime(analysis.start_time)
    self.assertEqual(event.timestamp.started, start)

    complete = timestamp_pb2.Timestamp()
    complete.FromDatetime(analysis.end_time)
    self.assertEqual(event.timestamp.completed, complete)

    self.assertEqual(event.detected_build_id, str(build_number))
    self.assertEqual(event.culprit_build_id, str(suspected_build_number))

    self.assertEqual(
        str(event.suspects),
        '[host: "chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "rev1"\nconfidence: 1.0\n]')
    self.assertEqual(
        str(event.culprit),
        'host: "chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "rev1"\nconfidence: 1.0\n')

    self.assertEqual(event.outcome, findit_pb2.CULPRIT)
    self.assertEqual(event.actions, [findit_pb2.REVERT_CREATED])

    self.assertEqual(event.failed_build_rules, ['CXX', 'LINK'])

  def testCreateCompileFailureAnalysisCompletionEventClComment(self):
    master = 'm'
    builder = 'b'
    build_number = 10
    step = 'compile'

    suspected_build_number = 1

    failure_info = {
        'failed_steps': {
            'compile': {
                'current_failure': 2,
                'first_failure': suspected_build_number,
            }
        }
    }
    signals_json = {
        'compile': {
            'files': {
                'a/b/c.cc': [307],
                'a/b/d.cc': [123],
            },
            'keywords': {},
            'failed_output_nodes': [
                'obj/a/b/test.c.o',
                'obj/a/b/test.d.o',
            ],
            'failed_edges': [{
                'rule': 'CXX',
                'output_nodes': ['obj/a/b/test.c.o'],
                'dependencies': ["a/b/c.cc", "new/c.cc"]
            }, {
                'rule': 'LINK',
                'output_nodes': ['obj/a/b/test.d.o'],
                'dependencies': []
            }]
        }
    }
    repo_name = 'chromium'
    revision = 'rev1'
    commit_position = 1

    try_job = WfTryJob.Create(master, builder, build_number)
    try_job.compile_results = {
        'culprit': {
            'repo_name': repo_name,
            'revision': revision,
            'commit_position': commit_position,
            'url': 'https://codereview.chromium.org/123',
            'status': suspected_cl_status.CORRECT
        }
    }
    try_job.put()

    culprit_cl = WfSuspectedCL.Create(repo_name, revision, commit_position)
    culprit_cl.cr_notification_status = analysis_status.COMPLETED
    culprit_cl.put()

    analysis = WfAnalysis.Create(master, builder, build_number)
    analysis.start_time = datetime.datetime(2017, 1, 1)
    analysis.end_time = datetime.datetime(2017, 1, 2)
    analysis.failure_info = failure_info
    analysis.signals = signals_json
    analysis.suspected_cls = [{
        'repo_name': repo_name,
        'revision': revision,
        'commit_position': commit_position,
        'url': 'https://codereview.chromium.org/123',
        'status': suspected_cl_status.CORRECT
    }]
    analysis.put()

    event = event_reporting.CreateCompileFailureAnalysisCompletionEvent(
        analysis)

    self.assertEqual(event.bucket_name, 'master.' + master)
    self.assertEqual(event.builder_name, builder)
    self.assertEqual(event.step_name, step)

    start = timestamp_pb2.Timestamp()
    start.FromDatetime(analysis.start_time)
    self.assertEqual(event.timestamp.started, start)

    complete = timestamp_pb2.Timestamp()
    complete.FromDatetime(analysis.end_time)
    self.assertEqual(event.timestamp.completed, complete)

    self.assertEqual(event.detected_build_id, str(build_number))
    self.assertEqual(event.culprit_build_id, str(suspected_build_number))

    self.assertEqual(
        str(event.suspects),
        '[host: "chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "rev1"\nconfidence: 1.0\n]')
    self.assertEqual(
        str(event.culprit),
        'host: "chromium-review.googlesource.com"\nproject: "chromium"\nref: '
        '"refs/heads/master"\nrevision: "rev1"\nconfidence: 1.0\n')

    self.assertEqual(event.outcome, findit_pb2.CULPRIT)
    self.assertEqual(event.actions, [findit_pb2.CL_COMMENTED])

    self.assertEqual(event.failed_build_rules, ['CXX', 'LINK'])
