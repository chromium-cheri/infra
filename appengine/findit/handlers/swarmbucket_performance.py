# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Handler for comparing the performance of tryjobs on swarming-backed bots."""
from datetime import datetime
from datetime import timedelta

from gae_libs.handlers.base_handler import BaseHandler
from gae_libs.handlers.base_handler import Permission
from libs import time_util
from model.flake.flake_try_job_data import FlakeTryJobData
from model.wf_try_job_data import WfTryJobData


def _GetStartEndDates(start, end):
  """Return the specified dates if both are correctly formatted.

  Otherwise use the last 30 days as the interval.
  """
  if start and end:
    try:
      start = datetime.strptime(start, '%Y-%m-%d')
      end = datetime.strptime(end, '%Y-%m-%d')
      return min(start, end), max(start, end)
    except (ValueError, TypeError):
      pass
  default_end = time_util.GetUTCNow()
  default_start = default_end - timedelta(days=30)
  return default_start, default_end


def _GetSwarmbucketBuilders():
  """Find bots that are available on swarming and buildbot.

  Returns:
    A dictionary that maps swarming builders like
    'luci.chromium.try/linux_variable' to buildbot builders like
    'tryserver.chromium.linux/linux_variable'
  """
  results = {}
  all_bots = FinditConfig().Get().builders_to_trybots
  for m in all_bots:
    for b in all_bots[m]:
      bot = all_bots[m][b]
      swarming_master = bot.get('swarmbucket_mastername')
      swarming_bot = bot.get('swarmbucket_trybot')
      buildbot_master = bot.get('mastername')
      buildbot_bot = bot.get('waterfall_trybot')
      if swarming_master and swarming_bot and buildbot_master and buildbot_bot:
        results['%s/%s' % (swarming_master,
                           swarming_bot)] = '%s/%s' % (buildbot_master,
                                                       buildbot_bot)
  return results


def _GetBotFromBuildbucketResponse(response):
  #TODO(move this to buildbucket_client.py or where appropriate.
  master = response['bucket']
  master = master[len('master.'):] if master.startswith('master.') else master
  for tag in response['tags']:
    k, v = tag.split(':', 1)
    if k == 'builder':
      return '%s/%s' % (master, v)
  logging.exception('Buildbucket response does not specify a builder tag')
  return None


def _FindRecentSwarmbucketJobs(start, end, builders):
  start_date, end_date = _GetStartEndDates(start, end)

  wf_try_job_query = WfTryJobData.query(WfTryJobData.created_time >= start_date,
                                        WfTryJobData.created_time < end_date)
  flake_try_job_query = FlakeTryJobData.query(
      FlakeTryJobData.created_time >= start_date,
      FlakeTryJobData.created_time < end_date)
  try_job_data_list = wf_try_job_query.fetch() + flake_try_job_query.fetch()

  # Find recent swarmbucket tryjobs.
  relevant_try_job_data = []
  for try_job_data in try_job_data_list:
    this_builder = _GetBotFromBuildbucketResponse(
        try_job_data.last_buildbucket_response)
    if this_builder in builders:
      relevant_try_job_data.append(try_job_data)
  return relevant_try_job_data


def _FindJobPairs(recent_jobs):
  """Search the try job entity for runs of the same job on buildbot.

  Args:
    recent_jobs (list): A list of try_job_data entities for swarmbucket runs.

  Returns:
    A list of pairs, where the first item of each pair will be the try_job_data
    entity taken from the input, and the second will be the try_job_data entity
    for the same job but run on buildbot, or None if no such job exists.
  """
  results = []
  for try_job_data in recent_jobs:
    matching_job_found = False
    builder = _GetBotFromBuildbucketResponse(
        try_job_data.last_buildbucket_response)
    try_job = try_job_data.try_job_key.get()
    for build_id in try_job.try_job_ids:
      other_try_job_data = WfTryJobData.Get(build_id)
      other_builder = _GetBotFromBuildbucketResponse(
          other_try_job_data.last_buildbucket_response)
      if swarmbucket_builders[builder] == other_builder:
        results.append(try_job_data, other_try_job_data)
        matching_job_found = True
        break

    if not matching_job_found:
      results.append(try_job_data, None)
  return results


class SwarmbucketPerformance(BaseHandler):
  PERMISSION_LEVEL = Permission.ADMIN

  def HandleGet(self):
    start = self.request.get('start_date')
    end = self.request.get('end_date')
    swarmbucket_builders = _GetSwarmbucketBuilders()

    recent_jobs = _FindRecentSwarmbucketJobs(start, end, swarmbucket_builders)

    rows = _FindJobPairs(recent_jobs)
    # TODO: make rows into actual data (dictionaries) 
    # - Create a handler that re-runs a job on buildbot
