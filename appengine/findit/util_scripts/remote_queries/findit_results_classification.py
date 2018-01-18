# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Classifies results of compile failure analyses."""

from datetime import datetime
import json
import os
import sys

_REMOTE_API_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)

sys.path.insert(1, _REMOTE_API_DIR)
from local_libs import remote_api

from common import constants
from common.waterfall import failure_type
from libs import analysis_status
from model.wf_analysis import WfAnalysis
from model.wf_try_job import WfTryJob


def main():
  # Set up the Remote API to use services on the live App Engine.
  remote_api.EnableRemoteApi(app_id='findit-for-me')

  start = datetime(2018, 1, 1, 0, 0, 0)
  cursor = None
  more = True

  results_classifications = {
    'only_suspect': {
      'count': 0,
      'builds': []
    },
    'only_culprit':{
      'count': 0,
      'builds': []
    },
    'both': {
      'count': 0,
      'builds': []
    },
    'neither': {
      'count': 0,
      'builds': []
    }
  }

  while more:
    analyses, cursor, more = WfAnalysis.query(
        WfAnalysis.build_start_time >= start).fetch_page(
            100, start_cursor=cursor)

    for analysis in analyses:
      if (analysis.status != analysis_status.COMPLETED or
          analysis.failure_type != failure_type.COMPILE or
          not analysis.failure_result_map or
          not analysis.result or not analysis.result.get('failures')):
        continue

      if analysis.failure_result_map.get(
          'compile') != analysis.key.pairs()[0][1]:
        # Only checks first failures.
        continue

      suspects = None
      for failure in analysis.result['failures']:
        if failure['step_name'] == constants.COMPILE_STEP_NAME:
          suspects = failure['suspected_cls']

      culprit = None
      try_job = WfTryJob.Get(*analysis.key.pairs()[0][1].split('/'))
      if try_job and try_job.compile_results:
        culprit = try_job.compile_results[-1].get('culprit')

      if suspects:
        if culprit:
          results_classifications['both']['count'] += 1
          results_classifications['both']['builds'].append(
              analysis.key.pairs()[0][1])
        else:
          results_classifications['only_suspect']['count'] += 1
          results_classifications['only_suspect']['builds'].append(
              analysis.key.pairs()[0][1])
      elif culprit:
        results_classifications['only_culprit']['count'] += 1
        results_classifications['only_culprit']['builds'].append(
          analysis.key.pairs()[0][1])
      else:
        results_classifications['neither']['count'] += 1
        results_classifications['neither']['builds'].append(
          analysis.key.pairs()[0][1])

  print json.dumps(results_classifications, indent=2)

if __name__ == '__main__':
  main()