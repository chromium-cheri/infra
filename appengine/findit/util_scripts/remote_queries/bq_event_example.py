# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import os
import sys

_FINDIT_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)
_THIRD_PARTY_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir, 'third_party')
sys.path.insert(1, _FINDIT_DIR)
sys.path.insert(0, _THIRD_PARTY_DIR)

from local_libs import remote_api
# Activate us as findit prod.
remote_api.EnableRemoteApi(app_id='findit-for-me')

import datetime
from services.event_reporting import ReportTestFlakeAnalysisCompletionEvent
from services.event_reporting import ReportCompileFailureAnalysisCompletionEvent
from google.protobuf import timestamp_pb2
from libs import analysis_status
from model.flake.flake_culprit import FlakeCulprit
from model.flake.master_flake_analysis import MasterFlakeAnalysis
from model.proto.gen import findit_pb2
from model import suspected_cl_status
from model.wf_try_job import WfTryJob
from model.wf_suspected_cl import WfSuspectedCL
from model.wf_analysis import WfAnalysis
from services import event_reporting
from waterfall.flake import triggering_sources

def TestFlake():
  # Your code here.
  master = 'master'
  builder = 'builder'
  step = 'step'
  test = 'test'

  build_number = 10
  # suspected_build_number = 5

  repo = 'chromium'
  revision = 'revision'
  culprit_commit_position = 2
  culprit = FlakeCulprit.Create(repo, revision, culprit_commit_position)

  suspect_1 = FlakeCulprit.Create(repo, revision, culprit_commit_position - 1)
  suspect_2 = FlakeCulprit.Create(repo, revision, culprit_commit_position)
  suspect_3 = FlakeCulprit.Create(repo, revision, culprit_commit_position + 1)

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

  ReportTestFlakeAnalysisCompletionEvent(analysis)

def TestCompileFailure():
  master = 'm'
  builder = 'b'
  build_number = 10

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

  ReportCompileFailureAnalysisCompletionEvent(analysis)

  try_job.key.delete()
  culprit_cl.key.delete()

def main():
  # TestFlake()
  TestCompileFailure()


if __name__ == '__main__':
  main()
