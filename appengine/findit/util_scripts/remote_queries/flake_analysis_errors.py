# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Pulls historical flake analysis data from Findit and prints a report."""
from datetime import datetime
from datetime import time
from datetime import timedelta
import os
import sys

from google.appengine.ext import ndb

_REMOTE_API_DIR = os.path.join(os.path.dirname(__file__), os.path.pardir)
sys.path.insert(1, _REMOTE_API_DIR)

import remote_api

from libs import time_util
from model import analysis_status
from model.flake.flake_swarming_task import FlakeSwarmingTask
from model.flake.flake_try_job import FlakeTryJob
from model.flake.flake_try_job_data import FlakeTryJobData
from model.flake.master_flake_analysis import MasterFlakeAnalysis


def _GetAnalysisUrl(analysis):
  return (
      'https://findit-for-me.appspot.com/waterfall/check-flake?key=%s' %
      analysis.key.urlsafe())


def _GetSuccessfulBuildNumbers(analysis):
  successful_build_numbers = []
  for data_point in analysis.data_points:
    if data_point.try_job_url:
      continue
    successful_build_numbers.append(data_point.build_number)
  return successful_build_numbers


def _GetSuccessfulTryJobCommitPositions(analysis):
  successful_commit_positions = []
  for data_point in analysis.data_points:
    if data_point.try_job_url:
      successful_commit_positions.append(data_point.commit_position)
  return successful_commit_positions


def _GetLastAttemptedSwarmingTask(
    master_name, builder_name, build_numbers, step_name, test_name, analysis):
  for build_number in build_numbers:
    flake_swarming_task = FlakeSwarmingTask.Get(
        master_name, builder_name, build_number, step_name, test_name)
    if (flake_swarming_task and
        build_number not in _GetSuccessfulBuildNumbers(analysis)):
      return flake_swarming_task
  return None


def _GetAnalyses(start_date, end_date):
  query = MasterFlakeAnalysis.query(
      ndb.AND(
          MasterFlakeAnalysis.request_time > start_date,
          MasterFlakeAnalysis.request_time < end_date))

  cursor = None
  more = True
  all_analyses = []
  failed_analyses = []

  while more:
    analyses, cursor, more = query.fetch_page(1000, start_cursor=cursor)
    all_analyses.extend(analyses)

  for analysis in all_analyses:
    if (analysis.status != analysis_status.COMPLETED or
        analysis.try_job_status == analysis_status.RUNNING or
        analysis.try_job_status == analysis_status.ERROR):
      failed_analyses.append(analysis)

  # Successfully-deduced swarming tasks:
  analyses_ready_for_investigation = []

  # Last-run swarming task nowhere to be found.
  analyses_with_no_swarming_task = []

  # Last-run swarming task deduced but no task id.
  analyses_with_no_task_id = []

  # Analyses stuck in an infinite loop.
  analyses_stuck = []

  # Try jobs were supposed to be running but could not be deduced.
  try_job_analyses_unknown = []

  # Try jobs with the last-run revision successfully dueduced.
  try_job_analyses_revisions_deduced = []

  # Try jobs stuck in an infinite loop.
  try_job_analyses_stuck = []

  for analysis in failed_analyses:
    master_name = analysis.master_name
    builder_name = analysis.builder_name
    build_number = analysis.build_number
    step_name = analysis.step_name
    test_name = analysis.test_name

    if analysis.suspected_flake_build_number:  # Try job failed.
      suspected_build = analysis.GetDataPointOfSuspectedBuild()
      blame_list = suspected_build.blame_list
      if analysis.data_points[-1].build_number is not None:
        # Try jobs never started.
        # Last-attempted revision should be the second-to-last commit.
        if not blame_list:
          if not analysis.error:
            analysis.status = analysis_status.ERROR
            analysis.try_job_status = analysis_status.ERROR
            analysis.error = {
                'error': 'No blame list to run try jobs on',
                'message': 'No blame list to run try jobs on'
            }
          # analysis.put()
          try_job_analyses_unknown.append(analysis)
          continue

        revision = suspected_build.blame_list[-2]

        if not analysis.last_attempted_revision:
          analysis.last_attempted_revision = revision

          if not analysis.error:
            analysis.status = analysis_status.ERROR
            analysis.try_job_status = analysis_status.ERROR
            analysis.error = {
                'error': 'unknown',
                'message': ('Error manually set for analysis still running '
                            'after 7 days with no progress')
            }
          # analysis.put()
        try_job_analyses_revisions_deduced.append(analysis)
      else:
        # Try jobs were running, but failed midway through.
        successful_commit_positions = _GetSuccessfulTryJobCommitPositions(
            analysis)

        if len(successful_commit_positions) > 1:
          previous_commit_position = successful_commit_positions[-1]
          second_previous_commit_position = successful_commit_positions[-2]
          step_size = second_previous_commit_position - previous_commit_position
          if step_size == 0:  # Reran same try job, must be stuck.
            if not analysis.error:
              analysis.try_job_status = analysis_status.ERROR
              analysis.status = analysis_status.ERROR
              analysis.error = {
                  'error': 'Look back algorithm',
                  'message': ('Infinite loop due to a bug that is fixed in '
                              'https://crbug.com/694748')
              }
              # analysis.put()
            try_job_analyses_stuck.append(analysis)
            continue
          elif step_size > 0:  # Looking back.
            deduced_commit_position = max(
                previous_commit_position - step_size - 1,  # Exponential search.
                suspected_build.GetCommitPosition(
                    suspected_build.blame_list[0]))  # Lower bound.
          else:  # Sequential search forward.
            deduced_commit_position = previous_commit_position + 1

          needs_updating = False
          deduced_revision = suspected_build.GetRevisionAtCommitPosition(
              deduced_commit_position)

          if not analysis.last_attempted_revision:
            analysis.last_attempted_revision = deduced_revision
            needs_updating = True

          if not analysis.error:
            needs_updating = True
            analysis.status = analysis_status.ERROR
            analysis.try_job_status = analysis_status.ERROR

            analysis.error = {
                'error': 'unknown',
                'message': ('Error manually set for analysis still running '
                            'after 7 days with no progress')
            }

          if needs_updating:
            pass  # analysis.put()
          try_job_analyses_revisions_deduced.append(analysis)
    else:  # Swarming rerun failed.
      if not analysis.data_points:
        # The first swarming task wast triggered but encountered issues.
        last_attempted_task = FlakeSwarmingTask.Get(
            master_name, builder_name, build_number, step_name, test_name)
        if last_attempted_task:
          last_attempted_task_id = last_attempted_task.task_id
          if last_attempted_task_id:
            if not analysis.last_attempted_swarming_task_id:
              analysis.last_attempted_swarming_task_id = last_attempted_task_id

              if not analysis.error:
                analysis.status = analysis_status.ERROR
                analysis.error = {
                    'error': 'unknown',
                    'message': ('Error manually set for analysis still running '
                                'after 7 days with no progress')
                }
              # analysis.put()
            analyses_ready_for_investigation.append(analysis)
          else:
            if not analysis.error:
              analysis.status = analysis_status.ERROR
              analysis.error = {
                  'error': 'unknown',
                  'message': 'No task_id for last-attempted swarming task'
              }
              # analysis.put()
            analyses_with_no_task_id.append(analysis)
        else:
          if not analysis.error:
            analysis.status = analysis_status.ERROR
            analysis.error = {
                'error': 'unknown',
                'message': ('Last-attempted FlakeSwarmingTask was not created '
                            'or was deleted unexpectedly')
            }
            # analysis.put()
          analyses_with_no_swarming_task.append(analysis)
      else:
        # Deduce what the last swarming task was.
        number_of_data_points = len(analysis.data_points)

        if number_of_data_points == 1:
          points_to_try = [build_number - 1]  # Exponential look back.
        else:
          previous_run_number = analysis.data_points[-1].build_number
          second_previous_run_number = analysis.data_points[-2].build_number
          step_size = second_previous_run_number - previous_run_number

          if step_size == 0:
            # Analysis was stuck runing the same task due to some bug in the
            # lookback algorithm.
            analyses_stuck.append(analysis)
            if not analysis.error:
              analysis.status = analysis_status.ERROR
              analysis.error = {
                  'error': 'Look back algorithm',
                  'message': ('Infinite loop due to a bug that is fixed in '
                              'https://crbug.com/694748')
              }
              # analysis.put()
            continue
          elif step_size > 0:
            points_to_try = [
                previous_run_number - step_size - 1, # Exponential look back.
                previous_run_number - 1, # Dived out, restart search.
                previous_run_number + 1  # Sequential search forward.
            ]
          else:
            points_to_try = [previous_run_number + 1]

        last_attempted_task = _GetLastAttemptedSwarmingTask(
            master_name, builder_name, points_to_try, step_name, test_name,
            analysis)
        if last_attempted_task:
          # The last attempted swarming task was successfully deduced.
          last_attempted_task_id = last_attempted_task.task_id
          if last_attempted_task_id:
            if not analysis.last_attempted_swarming_task_id:
              analysis.last_attempted_swarming_task_id = last_attempted_task_id
              if not analysis.error:
                analysis.status = analysis_status.ERROR
                analysis.error = {
                    'error': 'unknown',
                    'message': ('Error manually set for analysis still running '
                                'after 7 days with no progress')
                }
              # analysis.put()
            analyses_ready_for_investigation.append(analysis)
          else:
            if not analysis.error:
              analysis.status = analysis_status.ERROR
              analysis.error = {
                  'error': 'unknown',
                  'message': 'No task_id for last-attempted swarming task'
              }
            # analysis.put()
            analyses_with_no_task_id.append(analysis)
        else:
          # Could not determine the last attempted task. Possibly not triggered
          # Due to an error in the pipeline.

          if not analysis.error:
            analysis.status = analysis_status.ERROR
            analysis.error = {
                'error': 'unknown',
                'message': ('Last-attempted FlakeSwarmingTask was not created '
                            'or was deleted unexpectedly')
            }
            # analysis.put()

          analyses_with_no_swarming_task.append(analysis)

  return {
      'ready_for_investigation': analyses_ready_for_investigation,
      'stuck': analyses_stuck,
      'no_swarming_task': analyses_with_no_swarming_task, 
      'no_task_id': analyses_with_no_task_id,
      'try_job_analyses_unknown': try_job_analyses_unknown,
      'try_job_analyses_revisions_deduced': try_job_analyses_revisions_deduced,
      'try_job_analyses_stuck': try_job_analyses_stuck
  }


def _GetTryJobUrl(analysis):
  if not analysis.last_attempted_revision:
    return None
  try_job = FlakeTryJob.Get(
      analysis.master_name, analysis.builder_name, analysis.step_name,
      analysis.test_name, analysis.last_attempted_revision)
  if not try_job:
    return None

  try_job_ids = try_job.try_job_ids

  if not try_job_ids:
    return None

  try_job_data = FlakeTryJobData.Get(try_job_ids[-1])

  if not try_job_data:
    return None

  return try_job_data.try_job_url


def _CreateHtmlPage(analyses, start_date, end_date):
  html = """
      <style>
        table {
          border-collapse: collapse;
          border: 1px solid gray;
        }
        table td, th {
          border: 1px solid gray;
        }
      </style>"""

  html += '<b>Flake analyses from %s to %s (%s days)</b>' % (
      str(start_date), str(end_date), (end_date - start_date).days)

  ready_for_investigation = analyses['ready_for_investigation']

  if ready_for_investigation:
    html += ('<h2>Analyses with last-known swarming tasks '
             '(ready for investigation)</h2>')
    html += """
          <table>
            <tr>
              <th>Link to analysis</th>
              <th>Error (if detected)</th>
              <th>Last known swarming task</th>
            </tr>"""
    for analysis in ready_for_investigation:
      url = _GetAnalysisUrl(analysis)
      error = analysis.error or {'message': 'unknown/uninvestigated'}
      html += '<tr>'
      html += '<td><a href=' + url + ' target="_blank"' + '>analysis</a></td>'
      html += '<td>' + error['message'] +'</td>'
      html += '<td><a href="https://chromium-swarm.appspot.com/task?id='
      html += analysis.last_attempted_swarming_task_id
      html += '" target="_blank">' + analysis.last_attempted_swarming_task_id
      html += '</td>'
      html += '</tr>'

    html += '</table>'

  no_task_id = analyses['no_task_id']
  if no_task_id:
    html += ('<h2>Analyses with detected swarming tasks, but no task id. '
             'Likely there was an error reaching the swarming server.</h2>')
    html += """
          <table>
            <tr>
              <th>Link to analysis</th>
              <th>Error (if detected)</th>
            </tr>"""

    for analysis in no_task_id:
      url = _GetAnalysisUrl(analysis)
      error = analysis.error or {'message': 'unknown/uninvestigated'}
      html += '<tr>'
      html += '<td><a href=' + url + ' target="_blank"' + '>analysis</a></td>'
      html += '<td>' + error['message'] +'</td>'
      html += '</td>'
      html += '</tr>'

    html += '</table>'

  no_swarming_task = analyses['no_swarming_task']
  if no_swarming_task:
    html += ('<h2>Analyses with no detected swarming tasks. '
             'Likely there was an error in the pipeline</h2>')
    html += """
          <table>
            <tr>
              <th>Link to analysis</th>
              <th>Error (if detected)</th>
            </tr>"""

    for analysis in no_swarming_task:
      url = _GetAnalysisUrl(analysis)
      error = analysis.error or {'message': 'unknown/uninvestigated'}
      html += '<tr>'
      html += '<td><a href=' + url + ' target="_blank"' + '>analysis</a></td>'
      html += '<td>' + error['message'] +'</td>'
      html += '</td>'
      html += '</tr>'

    html += '</table>'

  stuck = analyses['stuck']
  if stuck:
    html += ('<h2>Analyses stuck in an infinite loop. Possibly due to a bug in '
             'the lookback algorithm.</h2>')
    html += """
          <table>
            <tr>
              <th>Link to analysis</th>
              <th>Error (if detected)</th>
            </tr>"""

    for analysis in stuck:
      url = _GetAnalysisUrl(analysis)
      error = analysis.error or {'message': 'unknown/uninvestigated'}
      html += '<tr>'
      html += '<td><a href=' + url + ' target="_blank"' + '>analysis</a></td>'
      html += '<td>' + error['message'] +'</td>'
      html += '</td>'
      html += '</tr>'

    html += '</table>'

    try_job_analyses_revisions_deduced = analyses[
        'try_job_analyses_revisions_deduced']
    if try_job_analyses_revisions_deduced:
      html += ('<h2>Analyses with running try jobs</h2>')
      html += """
            <table>
              <tr>
                <th>Link to analysis</th>
                <th>Error (if detected)</th>
                <th>Last-attempted revision</th>
                <th>Try job url</th>
              </tr>"""

      for analysis in try_job_analyses_revisions_deduced:
        url = _GetAnalysisUrl(analysis)
        error = analysis.error or {'message': 'unknown/uninvestigated'}
        html += '<tr>'
        html += '<td><a href=' + url + ' target="_blank"' + '>analysis</a></td>'
        html += '<td>' + error['message'] +'</td>'
        html += '<td>' + analysis.last_attempted_revision + '</td>'

        try_job_url = _GetTryJobUrl(analysis)
        if try_job_url:
          html += '<td><a href=' + try_job_url + ' target="_blank">' + 'url</a>'
          html += '</td>'
        else:
          html += '<td>No FlakeTryJob entity found</td>'
        html += '</tr>'

      html += '</table>'

    try_job_analyses_stuck = analyses['try_job_analyses_stuck']
    if try_job_analyses_stuck:
      html += ('<h2>Analyses with try jobs stuck in an infinite loop.</h2>')
      html += """
            <table>
              <tr>
                <th>Link to analysis</th>
                <th>Error (if detected)</th>
                <th>Last-attempted revision</th>
                <th>Try job url</th>
              </tr>"""

      for analysis in try_job_analyses_stuck:
        url = _GetAnalysisUrl(analysis)
        error = analysis.error or {'message': 'unknown/uninvestigated'}
        html += '<tr>'
        html += '<td><a href=' + url + ' target="_blank"' + '>analysis</a></td>'
        html += '<td>' + error['message'] +'</td>'
        html += '<td>' + analysis.last_attempted_revision + '</td>'

        try_job_url = _GetTryJobUrl(analysis)
        if try_job_url:
          html += '<td><a href=' + try_job_url + ' target="_blank">' + 'url</a>'
          html += '</td>'
        else:
          html += '<td></td>'
        html += '</tr>'

      html += '</table>'

    try_job_analyses_unknown = analyses['try_job_analyses_unknown']
    if try_job_analyses_unknown:
      html += ('<h2>Analyses with no blame list to run try jobs</h2>')
      html += """
            <table>
              <tr>
                <th>Link to analysis</th>
                <th>Error (if detected)</th>
              </tr>"""

      for analysis in try_job_analyses_unknown:
        url = _GetAnalysisUrl(analysis)
        error = analysis.error or {'message': 'unknown/uninvestigated'}
        html += '<tr>'
        html += '<td><a href=' + url + ' target="_blank"' + '>analysis</a></td>'
        html += '<td>' + error['message'] +'</td>'
        html += '</tr>'

      html += '</table>'

  return html


if __name__ == '__main__':
  # Set up the Remote API to use services on the live App Engine.
  remote_api.EnableRemoteApi(app_id='findit-for-me')

  midnight_today = datetime.combine(time_util.GetUTCNow(), time.min)

  # Skip 7 days to avoid analyses safely that may still be running.
  end_date = midnight_today - timedelta(days=7)
  start_date = end_date - timedelta(days=90)

  analyses = _GetAnalyses(start_date, end_date)
  data = _CreateHtmlPage(analyses, start_date, end_date)

  findit_tmp_dir = os.environ.get('TMP_DIR')
  if not findit_tmp_dir:
    findit_tmp_dir = os.getcwd()
  report_path = os.path.join(findit_tmp_dir, 'failed_flake_analyses.html')

  with open(report_path, 'w') as f:
    f.write(data)

  print 'Failed flake analyses report available at file://%s' % report_path

