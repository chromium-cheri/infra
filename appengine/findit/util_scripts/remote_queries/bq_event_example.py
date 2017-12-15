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

import google
google.__path__.insert(0, os.path.join(_THIRD_PARTY_DIR, 'google'))

from local_libs import remote_api
# Activate us as findit prod.
remote_api.EnableRemoteApi(app_id='findit-for-me')

import appengine
import datetime
from services.event_reporting import ReportFlakeAnalysisCompletionEvent
from google.protobuf import timestamp_pb2
from libs import analysis_status
from model.flake.flake_culprit import FlakeCulprit
from model.flake.master_flake_analysis import MasterFlakeAnalysis
from model.proto import findit_pb2
from model import suspected_cl_status
from model.wf_try_job import WfTryJob
from model.wf_suspected_cl import WfSuspectedCL
from model.wf_analysis import WfAnalysis
from services import event_reporting
from waterfall.flake import triggering_sources

def main():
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

  ReportFlakeAnalysisCompletionEvent(analysis)

if __name__ == '__main__':
  main()