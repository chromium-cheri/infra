# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
from datetime import datetime
from datetime import timedelta

from google.appengine.ext import ndb

from libs import time_util
from model.code_coverage import PresubmitCoverageData
from model.flake.flake import TestLocation
from services import bigquery_helper
from services import test_tag_util

_PAGE_SIZE = 100


def ExportPerClCoverageMetrics():
  """Reads presubmit coverage data from Datastore and exports
    it to a Bigquery table."""
  query = PresubmitCoverageData.query(
      PresubmitCoverageData.update_timestamp >= datetime.now() -
      timedelta(days=7))
  directory_to_component = test_tag_util.GetChromiumDirectoryToComponentMapping(
  )
  directory_to_team = test_tag_util.GetChromiumDirectoryToTeamMapping()
  total_rows = 0
  bigquery_rows = []
  more = True
  cursor = None
  while more:
    results, cursor, more = query.fetch_page(_PAGE_SIZE, start_cursor=cursor)
    for result in results:
      bqrow = _CreateBigqueryRow(result, directory_to_component,
                                 directory_to_team)
      if bqrow:
        bigquery_rows.append(bqrow)
        total_rows += 1
  logging.info('Total patchsets processed = %d', total_rows)
  bigquery_helper.ReportRowsToBigquery(bigquery_rows, 'findit-for-me',
                                       'code_coverage_summaries',
                                       'per_cl_coverage')


def _CreateBigqueryRow(coverage_data, directory_to_component,
                       directory_to_team):
  """Create a bigquery row for per cl coverage.

  Returns a dict whose keys are column names and values are column values
  corresponding to the schema of the bigquery table.

  Args:
  coverage_data (PresubmitCoverageData): The PresubmitCoverageData fetched
      from Datastore
  directory_to_component (dict): Mapping from directory to  component
  directory_to_team (dict): Mapping from directory to team
  """
  #if not coverage_data.incremental_percentages:
  #  return None
  incremental_coverage = []
  for coverage_percentage in coverage_data.incremental_percentages:
    path = coverage_percentage.path[2:] if coverage_percentage.path.startswith(
        "//") else coverage_percentage.path
    test_location = TestLocation(file_path=path)
    incremental_coverage.append({
        'total_lines':
            coverage_percentage.total_lines,
        'covered_lines':
            coverage_percentage.covered_lines,
        'path':
            path,
        'directory':
            test_tag_util.GetTestDirectoryFromLocation(test_location),
        'component':
            test_tag_util.GetTestComponentFromLocation(test_location,
                                                       directory_to_component),
        'team':
            test_tag_util.GetTestTeamFromLocation(test_location,
                                                  directory_to_team),
    })

  return {
      'cl_number': coverage_data.cl_patchset.change,
      'cl_patchset': coverage_data.cl_patchset.patchset,
      'server_host': coverage_data.cl_patchset.server_host,
      'coverage_timestamp': coverage_data.update_timestamp.isoformat(),
      'incremental_coverage': incremental_coverage,
      'insert_timestamp': time_util.GetUTCNow().isoformat()
  }
