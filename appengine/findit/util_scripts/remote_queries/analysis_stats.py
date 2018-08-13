# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
""" This file is to track metrics on analysis, success/error/etc."""

import argparse
import collections
import csv
import datetime
import json
import os
import re
import sys

# Append path of Findit root directory to import remote_api.
_FINDIT_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)
sys.path.insert(0, _FINDIT_DIR)

# Activate script as findit prod and set up sys.path properly.
from local_libs import remote_api
remote_api.EnableFinditRemoteApi()

# Add GAE and Findit imports below.
from google.appengine.ext import db
from google.appengine.ext import ndb

from libs import analysis_status
from libs import time_util
from model.flake.master_flake_analysis import MasterFlakeAnalysis

_FLAKE_URL_TEMPLATE = 'https://findit-for-me.appspot.com/waterfall/flake?key=%s'


def _IterateOverCompleteAnalyses(ndb_model_class, start_date, end_date, page_size):
  """Iterates over the analysis of the given model."""
  cursor = None
  more = True
  while more:
    query = ndb_model_class.query(ndb_model_class.request_time >= start_date,
                                  ndb_model_class.request_time < end_date)
    analyses, cursor, more = query.fetch_page(page_size, start_cursor=cursor)
    for analysis in analyses:
      if analysis.completed:
        yield analysis


def _ProduceDataForFlakeAnalysis(start_date, end_date, page_size):
  """
  Output:
    [
      {
        'failure_type': 'flake',
        'request_ts': date,
        'analysis_start_ts': date,
        'analysis_end_ts': date,
        'rerun': True|False,
        'failed': True|False,
        'reported_from_ci': True|False,
        'master': 'tryserver.chromium.linux',
        'builder': 'linux_chromium_rel_ng',
        'build': 123,
        'step': 'browser_tests (with patch)',
        'test': 'suite.PRE_test',
        'wf_master': 'chromium.linux',
        'wf_builder': 'Linux Tests',
        'wf_build': 234,
        'wf_step': 'browser_tests'
        'wf_test': 'suite.test',
      },
    ]
  """
  count = 0
  data = []
  for analysis in _IterateOverCompleteAnalyses(
      MasterFlakeAnalysis, start_date, end_date, page_size):
    if count % 100 == 0:
      print 'Processed %d' % count
      sys.stdout.flush()
    count += 1
    data.append({
        'failure_type': 'flake',
        'request_ts': analysis.request_time,
        'analysis_start_ts': analysis.start_time,
        'analysis_end_ts': analysis.end_time,
        'rerun': analysis.version_number > 1,
        'failed': analysis.failed,
        'reported_from_ci': 'tryserver' not in analysis.original_master_name,
        'master': analysis.original_master_name,
        'builder': analysis.original_builder_name,
        'build': analysis.original_build_number,
        'step': analysis.original_step_name,
        'test': analysis.original_test_name,
        'wf_master': analysis.master_name,
        'wf_builder': analysis.builder_name,
        'wf_build': analysis.build_number,
        'wf_step': analysis.step_name,
        'wf_test': analysis.test_name,
    })

  print 'Total analyses: %d' % count

  file_suffix = '%s-%s' % (
      time_util.FormatDatetime(start_date, '%Y-%m-%d'),
      time_util.FormatDatetime(end_date, '%Y-%m-%d'))
  with open('/tmp/findit.flake_analyses.%s.csv' % file_suffix, 'w') as f:
    field_names = [
        'failure_type',
        'request_ts',
        'analysis_start_ts',
        'analysis_end_ts',
        'rerun',
        'failed',
        'reported_from_ci',
        'master',
        'builder',
        'build',
        'step',
        'test',
        'wf_master',
        'wf_builder',
        'wf_build',
        'wf_step',
        'wf_test',
    ]
    writer = csv.DictWriter(f, fieldnames=field_names)
    writer.writeheader()
    writer.writerows(data)

  return data


if __name__ == '__main__':
  description = """
  By default, only generate a data report of aborted pipelines by root cause.
  To manipulate the data in ndb, please carefully update the code accordingly.
  """
  parser = argparse.ArgumentParser(description=description)
  parser.add_argument(
      '-s',
      '--start_date',
      required=True,
      type=time_util.DatetimeFromString,
      help='A date in format YYYY-mm-dd, at or after which data are included.')
  parser.add_argument(
      '-e',
      '--end_date',
      required=True,
      type=time_util.DatetimeFromString,
      help='A date in format YYYY-mm-dd, before which data are included.')
  parser.add_argument(
      '-p',
      '--page_size',
      type=int,
      default=1000,
      help='An integer, number of entries to pull from datastore at a time.')
  options = parser.parse_args(sys.argv[1:])

  _ProduceDataForFlakeAnalysis(options.start_date, options.end_date,
                               options.page_size)
