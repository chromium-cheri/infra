# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import datetime

from bigquery import client
from bigqueryhelper import helper

from google.appengine.ext import ndb
from google.protobuf.timestamp_pb2 import Timestamp

from libs import analysis_status
try:
  from model.proto import findit_pb2
  from model.proto.compile_analysis_pb2 import CompileAnalysisCompletionEvent
  from model.proto.test_analysis_pb2 import TestAnalysisCompletionEvent
except ImportError as e:
  print '`$ make proto` will build proto files.'
from model.wf_try_job import WfTryJob
from model.wf_suspected_cl import WfSuspectedCL

from waterfall.flake import triggering_sources

_DEFAULT_HOST = 'chromium-review.googlesource.com'
_DEFAULT_PROJECT = 'chromium'
_DEFAULT_REF = 'refs/heads/master'


def _CreateBigQueryClient():
  """Return a Bigquery client for the current project."""
  return client.Client()


def ReportTestFlakeAnalysisCompletionEvent(analysis):
  """Create a proto from analysis and send to to Bigquery."""
  bigquery_client = _CreateBigQueryClient()
  proto = CreateTestFlakeAnalysisCompletionEvent(analysis)
  helper.send_rows(bigquery_client, 'events', 'test', [proto])


def ReportTestFailureAnalysisCompletionEvent(analysis):
  """Create a proto from analysis and send to to Bigquery."""
  bigquery_client = _CreateBigQueryClient()
  protos = CreateTestFailureAnalysisCompletionEvent(analysis)
  helper.send_rows(bigquery_client, 'events', 'test', protos)


def ReportCompileFailureAnalysisCompletionEvent(analysis):
  """Create a proto from analysis and send to to Bigquery."""
  bigquery_client = _CreateBigQueryClient()
  proto = CreateCompileFailureAnalysisCompletionEvent(analysis)
  helper.send_rows(bigquery_client, 'events', 'compile', proto)


def _ExtractGeneralAnalysisInfo(analysis, event):
  """Extracts general information and stores it in a proto.

  Args:
    (BaseBuildModel, BaseAnalysis): Analysis to be extracted from.
    (TestAnalysisCompletionEventProto,
     CompileAnalysisCompletionEvent): Event proto to be written to.
  Returns:
    Event proto given as an argument.
  """
  event.bucket_name = 'master.' + analysis.master_name
  event.builder_name = analysis.builder_name

  def unix_time(dt):
    epoch = datetime.datetime.utcfromtimestamp(0)
    return int((dt - epoch).total_seconds())

  seconds = unix_time(analysis.start_time)
  event.timestamp.started.FromSeconds(seconds)
  seconds = unix_time(analysis.end_time)
  event.timestamp.completed.FromSeconds(seconds)

  event.detected_build_id = str(analysis.build_number)

  return event


def CreateTestFlakeAnalysisCompletionEvent(analysis):
  """Transform an analysis to an event proto.

  Args:
    analysis (MasterFlakeAnalysis): The analysis to be transformed.

  Returns:
    (TestAnalysisCompletionEvent) Proto used to report to BQ table.
  """
  event = TestAnalysisCompletionEvent()
  _ExtractGeneralAnalysisInfo(analysis, event)

  event.step_name = analysis.step_name
  event.test_name = analysis.test_name

  if analysis.suspected_flake_build_number:
    event.culprit_build_id = str(analysis.suspected_flake_build_number)

  culprit_key = analysis.culprit_urlsafe_key
  culprit = None
  if culprit_key:
    culprit = ndb.Key(urlsafe=culprit_key).get()
    assert culprit
    event.culprit.host = _DEFAULT_HOST
    event.culprit.project = _DEFAULT_PROJECT
    event.culprit.ref = _DEFAULT_REF
    event.culprit.confidence = analysis.confidence_in_culprit
    event.culprit.revision = culprit.revision

  suspect_keys = analysis.suspect_urlsafe_keys or []
  suspects = [
      ndb.Key(urlsafe=suspect_key).get() for suspect_key in suspect_keys
  ]
  for suspect in suspects:
    commit = event.suspects.add()
    commit.host = _DEFAULT_HOST
    commit.project = _DEFAULT_PROJECT
    commit.ref = _DEFAULT_REF
    commit.confidence = 1.0
    commit.revision = suspect.revision

  # Outcomes are mutually exclusive.
  if culprit:
    event.outcome = findit_pb2.CULPRIT
  elif suspects:
    event.outcome = findit_pb2.SUSPECT
  elif event.culprit_build_id:
    event.outcome = findit_pb2.REPRODUCIBLE
  else:
    event.outcome = findit_pb2.NOT_REPRODUCIBLE

  if culprit and culprit.cr_notification_status == analysis_status.COMPLETED:
    event.actions.append(findit_pb2.CL_COMMENTED)

  if (analysis.bug_id and
      analysis.bug_reported_by == triggering_sources.FINDIT_API):
    event.actions.append(findit_pb2.BUG_COMMENTED)

  if (analysis.bug_id and
      analysis.bug_reported_by == triggering_sources.FINDIT_PIPELINE):
    event.actions.append(findit_pb2.BUG_CREATED)

  return event


def _ExtractSuspectsForWfAnalysis(analysis, event):
  """Extracts general information and stores it in a proto.

  Args:
    (WfAnalysis): Analysis to be extracted from.
    (*AnalysisCompletionEventProto): Event proto to be written to.
  Returns:
    Event proto given as an argument.
  """
  suspects = analysis.suspected_cls or []
  for suspect in suspects:
    commit = event.suspects.add()
    commit.host = _DEFAULT_HOST
    commit.project = suspect['repo_name']
    commit.ref = _DEFAULT_REF
    commit.confidence = 1.0
    commit.revision = suspect['revision']


def CreateTestFailureAnalysisCompletionEvent(analysis):
  """Transform an analysis to an event proto.

  Args:
    analysis (WfAnalysis): The analysis to be transformed.

  Returns:
    (TestAnalysisCompletionEvent) Proto used to report to BQ table.
  """
  events = []

  for step in analysis.failure_info['failed_steps']:
    for test in analysis.failure_info['failed_steps'][step]['tests']:
      event = TestAnalysisCompletionEvent()
      _ExtractGeneralAnalysisInfo(analysis, event)

      event.step_name = step
      event.test_name = test

      event.culprit_build_id = str(analysis.failure_info['failed_steps'][step][
          'tests'][test]['first_failure'])

      try_job = WfTryJob.Get(analysis.master_name, analysis.builder_name,
                             analysis.build_number)
      # Culprit.
      if 'culprit' in try_job.test_results:
        event.culprit.host = _DEFAULT_HOST
        event.culprit.project = try_job.test_results['culprit']['repo_name']
        event.culprit.ref = _DEFAULT_REF
        event.culprit.confidence = 1.0
        event.culprit.revision = try_job.test_results['culprit']['revision']

      _ExtractSuspectsForWfAnalysis(analysis, event)

      # Outcomes are mutually exclusive.
      if event.culprit.host:
        event.outcome = findit_pb2.CULPRIT
      elif event.suspects:
        event.outcome = findit_pb2.SUSPECT
      else:
        # Assumption: Test failure always has a suspected build (unless error).
        # No reporting on error.
        event.outcome = findit_pb2.REPRODUCIBLE

      if event.culprit.host:
        culprit_cl = WfSuspectedCL.Get(event.culprit.project,
                                       event.culprit.revision)
        if culprit_cl.revert_submission_status == analysis_status.COMPLETED:
          event.actions.append(findit_pb2.REVERT_SUBMITTED)

        if culprit_cl.revert_status == analysis_status.COMPLETED:
          event.actions.append(findit_pb2.REVERT_CREATED)

        if (culprit_cl and
            culprit_cl.cr_notification_status == analysis_status.COMPLETED):
          event.actions.append(findit_pb2.CL_COMMENTED)

      events.append(event)

  return events


def CreateCompileFailureAnalysisCompletionEvent(analysis):
  """Transform an analysis to an event proto.

  Args:
    analysis (WfAnalysis): The analysis to be transformed.

  Returns:
    (CompileAnalysisCompletionEvent) Proto used to report to BQ table.
  """
  event = CompileAnalysisCompletionEvent()
  _ExtractGeneralAnalysisInfo(analysis, event)
  event.step_name = 'compile'

  event.culprit_build_id = str(
      analysis.failure_info['failed_steps']['compile']['first_failure'])

  try_job = WfTryJob.Get(analysis.master_name, analysis.builder_name,
                         analysis.build_number)
  # Culprit.
  if 'culprit' in try_job.compile_results:
    event.culprit.host = _DEFAULT_HOST
    event.culprit.project = try_job.compile_results['culprit']['repo_name']
    event.culprit.ref = _DEFAULT_REF
    event.culprit.confidence = 1.0
    event.culprit.revision = try_job.compile_results['culprit']['revision']

  _ExtractSuspectsForWfAnalysis(analysis, event)

  for edge in analysis.signals['compile']['failed_edges']:
    event.failed_build_rules.append(edge['rule'])

  # Outcomes are mutually exclusive.
  if event.culprit.host:
    event.outcome = findit_pb2.CULPRIT
  elif event.suspects:
    event.outcome = findit_pb2.SUSPECT
  else:
    # Assumption: Compile failure always has a suspected build (unless error).
    # No reporting on error.
    event.outcome = findit_pb2.REPRODUCIBLE

  # Actions should probably be repeated.
  if event.culprit.host:
    culprit_cl = WfSuspectedCL.Get(event.culprit.project,
                                   event.culprit.revision)
    if culprit_cl.revert_submission_status == analysis_status.COMPLETED:
      event.actions.append(findit_pb2.REVERT_SUBMITTED)

    if culprit_cl.revert_status == analysis_status.COMPLETED:
      event.actions.append(findit_pb2.REVERT_CREATED)

    if culprit_cl.cr_notification_status == analysis_status.COMPLETED:
      event.actions.append(findit_pb2.CL_COMMENTED)

  return event
