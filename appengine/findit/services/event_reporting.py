# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime
import httplib2
import json
import logging

from apiclient import discovery
from oauth2client import appengine as gae_oauth2client
from google.appengine.ext import ndb
from google.protobuf import json_format
from google.protobuf.timestamp_pb2 import Timestamp

from libs import analysis_status

from model.proto.gen import findit_pb2
from model.proto.gen.compile_analysis_pb2 import CompileAnalysisCompletionEvent
from model.proto.gen.test_analysis_pb2 import TestAnalysisCompletionEvent
from model.wf_try_job import WfTryJob
from model.wf_suspected_cl import WfSuspectedCL

from waterfall import waterfall_config
from waterfall.flake import triggering_sources

_PROJECT_ID = 'findit-for-me'
_DATASET_ID = 'events'
_TABLE_ID_TEST = 'test'
_TABLE_ID_COMPILE = 'compile'
_DEFAULT_HOST = 'chromium-review.googlesource.com'
_DEFAULT_PROJECT = 'chromium'
_DEFAULT_REF = 'refs/heads/master'


def _CreateBigQueryClient():
  """Returns a Bigquery client for the current project."""
  credentials = gae_oauth2client.AppAssertionCredentials(
      scope='https://www.googleapis.com/auth/bigquery')
  http = credentials.authorize(http=httplib2.Http(timeout=60))
  return discovery.build('bigquery', 'v2', http=http)

# pragma: no cover
def _BigQueryInsertRequest(client, datasetId, tableId, body):
  return bigquery_client.tabledata().insertAll(projectId=_PROJECT_ID,
                                               datasetId=datasetId,
                                               tableId=tableId,
                                               body=body).execute()

def ReportEventsToBigQuery(events, datasetId, tableId):
  bigquery_client = _CreateBigQueryClient()
  rows = [
    {
      'json': json.loads(json_format.MessageToJson(event,
                  including_default_value_fields=False,
                  preserving_proto_field_name=False))
    } for event in events]
  body = {
    'kind': 'bigquery#tableDataInsertAllRequest',
    'rows': rows,
  }

  response = _BigQueryInsertRequest(bigquery_client, datasetId, tableId, body)
  print response
  return response.get('insertErrors')

def ReportTestFlakeAnalysisCompletionEvent(analysis):
  """Creates a proto from analysis and send to Bigquery."""
  bigquery_client = _CreateBigQueryClient()
  proto = CreateTestFlakeAnalysisCompletionEvent(analysis)
  ReportEventsToBigQuery([proto], _DATASET_ID, _TABLE_ID_TEST)


def ReportCompileFailureAnalysisCompletionEvent(analysis):
  """Creates a proto from analysis and send to Bigquery."""
  bigquery_client = _CreateBigQueryClient()
  proto = CreateCompileFailureAnalysisCompletionEvent(analysis)
  ReportEventsToBigQuery([proto], _DATASET_ID, _TABLE_ID_COMPILE)


def _ExtractGeneralAnalysisInfo(analysis, event):
  """Extracts general information and stores it in a proto.

  Args:
    analysis (BaseBuildModel, BaseAnalysis): Analysis to be extracted from.
    event (TestAnalysisCompletionEvent,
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

  event.detected_build_number = analysis.build_number

  return event


def CreateTestFlakeAnalysisCompletionEvent(analysis):
  """Transforms a flake analysis to an event proto.

  Args:
    analysis (MasterFlakeAnalysis): The analysis to be transformed.

  Returns:
    (TestAnalysisCompletionEvent) Proto used to report to BQ table.
  """
  event = TestAnalysisCompletionEvent()
  event.flake = True
  _ExtractGeneralAnalysisInfo(analysis, event)

  event.step_name = analysis.step_name
  event.test_name = analysis.test_name

  if analysis.suspected_flake_build_number:
    event.culprit_build_number = analysis.suspected_flake_build_number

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
    commit.revision = suspect.revision

  # Outcomes.

  if culprit:
    # Culprit was identified from a regression range.
    event.outcomes.append(findit_pb2.CULPRIT)

  if suspects:
    # Suspects were identified from a regression range but no culprit was found.
    event.outcomes.append(findit_pb2.SUSPECT)

  if analysis.suspected_flake_build_number is not None:
    # Regression range was found but no further findings.
    event.outcomes.append(findit_pb2.REPRODUCIBLE)

  if len(analysis.data_points) <= 1:
    # More than one datapoint is required for a reproducible result.
    event.outcomes.append(findit_pb2.NOT_REPRODUCIBLE)

  # Actions.

  if culprit and culprit.cr_notification_status == analysis_status.COMPLETED:
    event.actions.append(findit_pb2.CL_COMMENTED)

  # Check that a bug_id was found, it was reported by findit, and that the
  # confidence for the finding is high so that we know that findit commented
  # on the bug that was given through an API trigger.
  flake_settings = waterfall_config.GetCheckFlakeSettings()
  min_confidence = flake_settings.get('minimum_confidence_score_to_run_tryjobs')
  if (analysis.bug_id and
      hasattr(analysis, 'bug_reported_by') and
      analysis.bug_reported_by == triggering_sources.FINDIT_API and
      analysis.confidence_in_suspected_build >= min_confidence):
    event.actions.append(findit_pb2.BUG_COMMENTED)

  if (analysis.bug_id and
      hasattr(analysis, 'bug_reported_by') and
      analysis.bug_reported_by == triggering_sources.FINDIT_PIPELINE):
    event.actions.append(findit_pb2.BUG_CREATED)

  return event


def _ExtractSuspectsForWfAnalysis(analysis, event):
  """Extracts information from Wf analysis and stores it in a proto.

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
    commit.revision = suspect['revision']

  return event


def CreateCompileFailureAnalysisCompletionEvent(analysis):
  """Transforms a compile failure analysis to an event proto.

  Args:
    analysis (WfAnalysis): The analysis to be transformed.
  Returns:
    (CompileAnalysisCompletionEvent) Proto used to report to BQ table.
  """
  event = CompileAnalysisCompletionEvent()
  _ExtractGeneralAnalysisInfo(analysis, event)
  event.step_name = 'compile'

  event.culprit_build_number = (
      analysis.failure_info['failed_steps']['compile']['first_failure'])

  try_job = WfTryJob.Get(analysis.master_name, analysis.builder_name,
                         event.culprit_build_number)
  # Culprit.
  if (try_job and
      try_job.compile_results and 'culprit' in try_job.compile_results[-1]):
    event.culprit.host = _DEFAULT_HOST
    event.culprit.project = try_job.compile_results[-1]['culprit']['repo_name']
    event.culprit.ref = _DEFAULT_REF
    event.culprit.revision = try_job.compile_results[-1]['culprit']['revision']

  event = _ExtractSuspectsForWfAnalysis(analysis, event)

  if (analysis.signals and analysis.signals.get('compile') and
      analysis.signals['compile'].get('failed_edges')):
    # Use a set to avoid adding duplicates here.
    rules = set()
    for edge in analysis.signals['compile']['failed_edges']:
      rules.add(edge['rule'])
    event.failed_build_rules.extend(rules)

  # Outcomes.

  if event.culprit.host:
    # Culprit was identified from a regression range.
    event.outcomes.append(findit_pb2.CULPRIT)

  if event.suspects:
    # Suspects were identified from a regression range but no culprit was found.
    event.outcomes.append(findit_pb2.SUSPECT)

  # Actions.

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
