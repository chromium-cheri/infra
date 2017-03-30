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

from model import analysis_status
from model.flake.master_flake_analysis import MasterFlakeAnalysis
from model.flake.flake_swarming_task import FlakeSwarmingTask
from libs import time_util


def _GetAnalysisUrl(analysis):
  return (
      'https://findit-for-me.appspot.com/waterfall/check-flake?key=%s' %
      analysis.key.urlsafe())


def _GetSuccessfulBuildNumbers(analysis):
  successful_build_numbers = []
  for data_point in analysis.data_points:
    successful_build_numbers.append(data_point.build_number)
  return successful_build_numbers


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
  analyses = query.fetch()

  failed_analyses = []
  for analysis in analyses:
    if analysis.status != analysis_status.COMPLETED:
      failed_analyses.append(analysis)

  # Successfully-deduced swarming tasks:
  analyses_ready_for_investigation = []

  # Last-run swarming task nowhere to be found.
  analyses_with_no_swarming_task = []

  # Last-run swarming task deduced but no task id.
  analyses_with_no_task_id = []

  # Analyses stuck in an infinite loop.
  analyses_stuck = []

  for analysis in failed_analyses:
    master_name = analysis.master_name
    builder_name = analysis.builder_name
    build_number = analysis.build_number
    step_name = analysis.step_name
    test_name = analysis.test_name

    if not analysis.data_points:
      # The first swarming task wast trigered but encountered issues.
      last_attempted_task = FlakeSwarmingTask.Get(
          master_name, builder_name, build_number, step_name, test_name)
      if last_attempted_task:
        last_attempted_task_id = last_attempted_task.task_id
        if last_attempted_task_id:
          if not analysis.last_attempted_swarming_task_id:
            analysis.last_attempted_swarming_task_id = last_attempted_task_id
            # analysis.put()
          analyses_ready_for_investigation.append(analysis)
        else:
          analyses_with_no_task_id.append(analysis)
      else:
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
            # analysis.put()
          analyses_ready_for_investigation.append(analysis)
        else:
          analyses_with_no_task_id.append(analysis)
      else:
        # Could not determine the last attempted task. Possibly not triggered
        # Due to an error in the pipeline.
        analyses_with_no_swarming_task.append(analysis)

  return {
      'ready_for_investigation': analyses_ready_for_investigation,
      'stuck': analyses_stuck,
      'no_swarming_task': analyses_with_no_swarming_task, 
      'no_task_id': analyses_with_no_task_id
  }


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
    html += ('<h2>Analyses stuck in an infinite loop. Possible due to a bug in '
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

  return html


if __name__ == '__main__':
  # Set up the Remote API to use services on the live App Engine.
  remote_api.EnableRemoteApi(app_id='findit-for-me')

  midnight_today = datetime.combine(time_util.GetUTCNow(), time.min)

  # Skip 7 days to avoid analyses safely that may still be running.
  end_date = midnight_today - timedelta(days=7)
  start_date = end_date - timedelta(days=30)

  analyses = _GetAnalyses(start_date, end_date)
  data = _CreateHtmlPage(analyses, start_date, end_date)

  findit_tmp_dir = os.environ.get('TMP_DIR')
  if not findit_tmp_dir:
    findit_tmp_dir = os.getcwd()
  report_path = os.path.join(findit_tmp_dir, 'failed_flake_analyses.html')

  with open(report_path, 'w') as f:
    f.write(data)

  print 'Failed flake analyses report available at file://%s' % report_path

