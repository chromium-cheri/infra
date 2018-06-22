# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Collects metrics on time on culprit findings by Findit.
From CLs committing, to failures occurring, and to culprits being identified.
"""

import argparse
import collections
import datetime
import json
import os
import sys
import time

import numpy as np
import matplotlib.pyplot as plt

_FINDIT_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)
sys.path.insert(1, _FINDIT_DIR)

from local_libs import remote_api
# Activate us as findit prod and set up PYTHONPATH properly.
remote_api.EnableFinditRemoteApi()

from google.appengine.ext import ndb

from common.findit_http_client import FinditHttpClient
from common.waterfall import failure_type
from gae_libs.gitiles.cached_gitiles_repository import CachedGitilesRepository
from infra_api_clients.codereview import codereview_util
from libs import analysis_status
from libs import time_util
from model import analysis_approach_type
from model.flake.flake_culprit import FlakeCulprit
from model.flake.master_flake_analysis import MasterFlakeAnalysis
from model.wf_analysis import WfAnalysis
from model.wf_swarming_task import WfSwarmingTask
from model.wf_suspected_cl import WfSuspectedCL
from model.wf_try_job import WfTryJob
from model.wf_try_job_data import WfTryJobData
from model.flake.flake_culprit import FlakeCulprit
from model.flake.master_flake_analysis import MasterFlakeAnalysis
from waterfall import buildbot
from waterfall import build_util
from waterfall import suspected_cl_util
#from waterfall.flake import triggering_sources


def _CalculateCulpritMetrics(start_date, end_date, page_size):
  """
  output:
  """

  """
  Output:
   "git_commit": {
     "by_heuristic": True|False,
     "by_tryjob": True|False,
     "builds": {
       "master": {
         "builder": [b1, b2, ...],
       }
     },
   }
  """
  culprit_to_builds = _GetAllCulpritsForCompileAndTestFailures(start_date, end_date, page_size)
  """
  Output:
    "git_commit": {
      "first_build_failure_time": datetime,
      "num_of_failures": 123,
      "compile_failure": True|False,
      "test_failure": True|False,
      "suspect_time": datetime,  # Optional.
      "culprit_time": datetime,  # Optional.
    }
  """
  analysis_info = _GetAnalysisInfo(culprit_to_builds)
  """
  Output:
    "git_commit": {
      "author_email": "author@email.com",
      "commit_timestamp": datetime,
      "first_revert_by": "author@email.com",
      "first_revert_created_timestamp": datetime,
      "revert_committed_timestamp": datetime, # Optional.
    }
  """
  culprit_info = _GetGerritInfo(culprit_to_builds.keys())

  data = collections.defaultdict(list)
  false_positives = collections.defaultdict(list)
  for git_hash in culprit_to_builds:
    failure_type = ''
    if analysis_info[git_hash]['compile_failure'] and analysis_info[git_hash]['test_failure']:
      failure_type = 'both'
    elif analysis_info[git_hash]['compile_failure']:
      failure_type = 'compile'
    else:
      failure_type = 'test'

    if not culprit_info.get(git_hash):
      print '%s has no reverts' % git_hash
      false_positives[failure_type].append(git_hash)
      continue

    failure_timestamp = analysis_info[git_hash]['first_build_failure_time']
    detection_time = (failure_timestamp - culprit_info[git_hash]['commit_timestamp']).total_seconds()

    suspect_time = -1
    if analysis_info[git_hash].get('suspect_time'):
      suspect_time = (analysis_info[git_hash]['suspect_time'] - failure_timestamp).total_seconds()
    auto_culprit_time = -1
    if analysis_info[git_hash].get('culprit_time'):
      auto_culprit_time = (analysis_info[git_hash]['culprit_time'] - failure_timestamp).total_seconds()

    first_revert_created_timestamp = culprit_info[git_hash]['first_revert_created_timestamp']
    first_action_time = (first_revert_created_timestamp - failure_timestamp).total_seconds()
    auto_revert = culprit_info[git_hash]['first_revert_by'].startswith('findit-for-me@')
    manual_culprit_time = -1
    auto_revert_time = -1
    if not auto_revert:
      manual_culprit_time = first_action_time
    else:
      auto_revert_time = first_action_time

    identify_time = min([t for t in [suspect_time, auto_culprit_time, manual_culprit_time] if t > 0] or [-1])

    if suspect_time > 60*60*2 or auto_culprit_time > 60*60*2:
      print '!!!!Finding time is too long %s: suspect %s, culprit %s' % (git_hash, suspect_time, auto_culprit_time)

    resolve_time = -1
    revert_committed_timestamp = culprit_info[git_hash].get('revert_committed_timestamp')
    if revert_committed_timestamp:
      resolve_time = (revert_committed_timestamp - failure_timestamp).total_seconds() - identify_time

    data[failure_type].append({
        'failed_build_count': analysis_info[git_hash]['num_of_failures'],
        'commit_to_failure_time_minutes': detection_time,
        'failure_to_auto_suspect_time_minutes': suspect_time,
        'failure_to_auto_culprit_time_minutes': auto_culprit_time,
        'failure_to_auto_revert_time_minutes': auto_revert_time,
        'failure_to_manual_culprit_time_minutes': manual_culprit_time,
        'failure_to_identify_time_minutes': identify_time,
        'identify_to_resolve_time_minutes': resolve_time,
    })

  print '*' * 80
  print 'culprits: ', data
  print '-' * 80
  for failure_type, l in false_positives.iteritems():
    print '%s has %d false positives: %r' %(failure_type, len(l), l)
  print '-' * 80

  def Format(s, action):
    if action == 'failed_build_count':
      return '%.1f' % s
    else:
      return '%.1f'% (s/60.0)
    h = s / 3600
    s = s % 3600
    m = s / 60
    s = s % 60
    return '%02d:%02d:%02d' % (h, m, s)

  def Percentile(values, p, action):
    s = np.percentile(values, p)
    return Format(s, action)

  print 'failure_type\tmetric\ttotal_data_points\tp50\tp70\tp90\tmin\tavg\tmax'
  for failure_type in sorted(data.keys()):
    culprits = data[failure_type]
    for action in sorted(culprits[0].keys()):
      values = [v[action] for v in culprits if v[action] > 0]
      if len(values) == 0:
        print failure_type, '\t', action, '\t', len(values), '\t', 0, '\t', 0, '\t', 0, '\t', 0, '\t', 0, '\t', 0
      else:
        print failure_type, '\t', action, '\t', len(values), '\t', Percentile(values, 50, action), '\t', Percentile(values, 70, action), '\t', Percentile(values, 90, action), '\t', Format(min(values), action), '\t', Format(sum(values) * 1.0 / len(values), action), '\t', Format(max(values), action)


def _GetAnalysisInfo(culprit_to_builds):
  """
  Output:
    "git_commit": {
      "first_build_failure_time": datetime,
      "num_of_failures": 123,
      "suspect_time": datetime,
      "culprit_time": datetime,
      "compile_failure": True|False,
      "test_failure": True|False,
    }
  """
  data = collections.defaultdict(dict)
  NOW = datetime.datetime.now()
  for git_hash, info in culprit_to_builds.iteritems():
    num_of_failures = 0
    is_compile_failure = False
    is_test_failure = False
    first_build_failure_time = NOW
    suspect_time = NOW
    culprit_time = NOW
    for master, builders in info['builds'].iteritems():
      for builder, builds in builders.iteritems():
        num_of_failures += 1

        first_build = min(builds)
        _, build_info = build_util.GetBuildInfo(master, builder, first_build)
        is_compile_failure = is_compile_failure or ('compile' in build_info.not_passed_steps)
        is_test_failure = is_test_failure or ('compile' not in build_info.not_passed_steps)

        if first_build_failure_time > build_info.build_end_time:
          first_build_failure_time = build_info.build_end_time

        current_suspect_time = None
        current_culprit_time = None
        # Find culprit time.
        if info['by_tryjob']:
          try_job = WfTryJob.Get(master, builder, first_build)
          if try_job and try_job.try_job_ids:
            try_job_data = WfTryJobData.Get(try_job.try_job_ids[0])
            if not try_job_data:
              print '!!!!Missing try job data: %s' % try_job.try_job_ids[0]
            elif try_job_data.culprits:
              has_culprit = False
              if try_job_data.try_job_type in ('test', 'compile'):
                for _, value in try_job_data.culprits.iteritems():
                  if isinstance(value, basestring):  # {'compile': u'git_hash'}
                    if value == git_hash:
                      has_culprit = True
                      break
                  elif isinstance(value, dict):  # {'test_step': {'test_case': u'git_hash'}}
                    for _, culprit in value.iteritems():
                      if culprit == git_hash:
                        has_culprit = True
                        break
              else:
                print '!!!!Unknown try job type: %s' % try_job_data.try_job_type
              if has_culprit:
                current_suspect_time = try_job_data.created_time or try_job_data.request_time
                current_culprit_time = try_job_data.end_time

        # Find suspect time.
        if not current_suspect_time:
          heuristic_analysis = WfAnalysis.Get(master, builder, first_build)
          if (heuristic_analysis.start_time - heuristic_analysis.build_start_time).total_seconds() > 60*60*24:
            print '!!!!Skip one rerun of heuristic analysis: %s' % buildbot.CreateBuildUrl(master, builder, first_build)
          else:
            has_suspect = False
            for suspect in heuristic_analysis.suspected_cls:
              if suspect['revision'] == git_hash:
                has_suspect = True
                break
            if has_suspect:
              current_suspect_time = heuristic_analysis.end_time
            #else:
            #  print '!!!!!', git_hash, 'not in suspect list', heuristic_analysis.suspected_cls
            #  print '!!!!!build: %s' % buildbot.CreateBuildUrl(master, builder, first_build)
            #  import pdb; pdb.set_trace()

        # Update suspect/culprit time.
        if current_suspect_time and current_suspect_time < suspect_time:
          suspect_time = current_suspect_time
        if current_culprit_time and current_culprit_time < culprit_time:
          culprit_time = current_culprit_time

    analysis_info = {
        'first_build_failure_time': first_build_failure_time,
        'num_of_failures': num_of_failures,
        'compile_failure': is_compile_failure,
        'test_failure': is_test_failure,
    }
    if suspect_time < NOW:
      analysis_info['suspect_time'] = suspect_time
    if culprit_time < NOW:
      analysis_info['culprit_time'] = culprit_time
    data[git_hash] = analysis_info

  #print json.dumps(data, indent=2, sort_keys=True, default=str)
  #print '-' * 80
  return data


def _GetAllCulpritsForCompileAndTestFailures(start_date, end_date, page_size):
  """
  Output:
   "git_commit": {
     "builds": {
       "master": {
         "builder": [b1, b2, ...],
       }
     },
     "by_heuristic": True|False,
     "by_tryjob": True|False,
   }
  """
  cursor = None
  more = True

  data = collections.defaultdict(dict)

  query = WfSuspectedCL.query(WfSuspectedCL.identified_time >= start_date,
                              WfSuspectedCL.identified_time < end_date)
  while more:
    suspects, cursor, more = query.fetch_page(page_size, start_cursor=cursor)
    print 'Processing %d, more=%s' % (len(suspects), more)
    for suspect in suspects:
      info = data[suspect.revision]
      info['by_heuristic'] = analysis_approach_type.HEURISTIC in suspect.approaches
      info['by_tryjob'] = analysis_approach_type.TRY_JOB in suspect.approaches
      builds = collections.defaultdict(lambda: collections.defaultdict(list))
      for build_id in suspect.builds:
        master, builder, build = build_id.split('/')
        builds[master][builder].append(int(build))
      info['builds'] = builds

  #print json.dumps(data, indent=2, sort_keys=True)
  #print '-' * 20, '%d culprits' % len(data), '-' * 20
  #import pdb; pdb.set_trace()
  return data


def _GetAllCulpritsForFlakeFailures(start_date, end_date, page_size):
  """
  Output:
    "git_commit": {
      "analyses": [MasterFlakeAnalysis_ndb_key],
      "identified_time": date,
    }
  """
  cursor = None
  more = True
  data = collections.defaultdict(dict)

  query = FlakeCulprit.query(FlakeCulprit.identified_time >= start_date,
                             FlakeCulprit.identified_time < end_date)
  while more:
    suspects, cursor, more = query.fetch_page(page_size, start_cursor=cursor)
    print 'Processing %d, more=%s' % (len(suspects), more)
    for suspect in suspects:
      info = data[suspect.revision]
      info['identified_time'] = suspect.identified_time
      info['analyses'] = [ndb.Key(s) for s in suspect.flake_analysis_urlsafe_keys]
  import pdb; pdb.set_trace()


def _GetGerritInfo(commits):
  """
  Output:
    "git_commit": {
      "author_email": "author@email.com",
      "commit_timestamp": datetime,
      "first_revert_by": "author@email.com",
      "first_revert_created_timestamp": datetime,
      "revert_committed_timestamp": datetime,
    }
  """
  data = collections.defaultdict(dict)
  repo = CachedGitilesRepository(
      FinditHttpClient(), 'https://chromium.googlesource.com/chromium/src.git')

  def CompareTime(time1, time2):
    if time1.timestamp > time2.timestamp:
      return 1
    elif time1.timestamp < time2.timestamp:
      return -1
    else:
      return 0

  for git_hash in commits:
    change_log = repo.GetChangeLog(git_hash)
    info = {
        'author_email': change_log.author.email,
        'commit_timestamp': change_log.committer.time,
    }

    review_server_host = change_log.review_server_host
    review_change_id = change_log.review_change_id
    if not review_server_host or not review_change_id:
      print '!!!!!!Skipped, can not get code-review info: %s' % git_hash
      continue
    codereview = codereview_util.GetCodeReviewForReview(review_server_host)
    cl_details = codereview.GetClDetails(review_change_id)
    if not cl_details:
      print '!!!!!!Failed to get CL details: %s, %s' % (review_change_id, change_log.code_review_url)
      continue
    reverts = cl_details.GetRevertCLsByRevision(git_hash)

    if not reverts:
      print '!!!!!!No revert created for: %s' % change_log.code_review_url
      continue

    # Find the first revert.
    reverts.sort(cmp=CompareTime)
    info['first_revert_by'] = reverts[0].reverting_user_email
    info['first_revert_created_timestamp'] = reverts[0].timestamp

    # Find the committed revert.
    revert_commits = []
    for revert in reverts:
      if not revert.reverting_cl:
        print '!!!!! can not get info of the reverting CL for %s' % git_hash
        continue
      revert_commits.extend(revert.reverting_cl.commits)
    revert_commits.sort(cmp=CompareTime)
    if revert_commits:
      info['revert_committed_timestamp'] = revert_commits[0].timestamp

    data[git_hash] = info

  #print json.dumps(data, indent=2, sort_keys=True, default=str)
  #print '-' * 80
  return data


if __name__ == '__main__':
  description = """
  To collect metrics in finding culprits for compile/test/flake failures."""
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

  #_CalculateCulpritMetrics(options.start_date, options.end_date,
  #                         options.page_size)
  _GetAllCulpritsForFlakeFailures(options.start_date, options.end_date,
                                  options.page_size)
