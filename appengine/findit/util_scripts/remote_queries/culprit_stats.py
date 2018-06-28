# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Collects metrics on time on culprit findings by Findit.
From CLs committing, to failures occurring, and to culprits being identified.
"""

import argparse
import base64
import collections
import csv
import datetime
import json
import os
import sys
import time

_FINDIT_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)
sys.path.insert(1, _FINDIT_DIR)

from local_libs import remote_api
# Activate us as findit prod and set up PYTHONPATH properly.
remote_api.EnableFinditRemoteApi()

from google.appengine.ext import ndb

from common.findit_http_client import FinditHttpClient
from gae_libs.gitiles.cached_gitiles_repository import CachedGitilesRepository
from infra_api_clients.codereview import codereview_util
from libs import time_util
from model import analysis_approach_type
from model.flake.flake_culprit import FlakeCulprit
from model.flake.master_flake_analysis import MasterFlakeAnalysis
from model.wf_analysis import WfAnalysis
from model.wf_suspected_cl import WfSuspectedCL
from model.wf_try_job import WfTryJob
from model.wf_try_job_data import WfTryJobData
from waterfall import buildbot
from waterfall import build_util


def _ComputeMetricDataOfCulpritForTestCompileFailures(start_date, end_date, page_size):

  """
  Output:
   "git_commit": {
     "identified_time": date,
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

  data = []
  false_positives = []
  for git_hash in culprit_to_builds:
    failure_type = ''
    if analysis_info[git_hash]['compile_failure'] and analysis_info[git_hash]['test_failure']:
      # If a CL caused both compile and test failures, treat it as compile
      # failure only since it usually happened earlier.
      failure_type = 'compile'
    elif analysis_info[git_hash]['compile_failure']:
      failure_type = 'compile'
    else:
      failure_type = 'test'

    if not culprit_info.get(git_hash):
      print '%s has no reverts' % git_hash
      false_positives.append({
          'failure_type': failure_type,
          'culprit': git_hash,
          'identified_time': culprit_to_builds[git_hash]['identified_time'],
          'num_of_failures': analysis_info[git_hash]['num_of_failures'],
          'urlsafe_key': culprit_to_builds[git_hash]['urlsafe_key'],
      })
      continue

    suspect_ts = analysis_info[git_hash].get('suspect_time')
    culprit_ts = analysis_info[git_hash].get('culprit_time')
    first_revert_create_ts = culprit_info[git_hash]['first_revert_created_timestamp']

    data.append({
        'failure_type': failure_type,
        'culprit': git_hash,
        'identified_time': culprit_to_builds[git_hash]['identified_time'],
        'num_of_failures': analysis_info[git_hash]['num_of_failures'],
        'commit_ts': culprit_info[git_hash]['commit_timestamp'],
        'first_build_failure_ts': analysis_info[git_hash]['first_build_failure_time'],
        'first_analysis_start_ts': analysis_info[git_hash]['analysis_start_time'],
        'suspect_ts': analysis_info[git_hash].get('suspect_time'),
        'culprit_ts': analysis_info[git_hash].get('culprit_time'),
        'first_revert_create_ts': culprit_info[git_hash]['first_revert_created_timestamp'],
        'first_revert_by': culprit_info[git_hash]['first_revert_by'],
        'revert_commit_ts': culprit_info[git_hash].get('revert_committed_timestamp'),
    })

  return data, false_positives


def _GetAnalysisInfo(culprit_to_builds):
  """
  Output:
    "git_commit": {
      "first_build_failure_time": datetime,
      "num_of_failures": 123,
      "analysis_start_time": datetime,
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
    analysis_start_time = NOW
    suspect_time = NOW
    culprit_time = NOW
    for master, builders in info['builds'].iteritems():
      for builder, builds in builders.iteritems():
        num_of_failures += 1

        first_build = min(builds)
        heuristic_analysis = WfAnalysis.Get(master, builder, first_build)
        if analysis_start_time > heuristic_analysis.start_time:
          analysis_start_time = heuristic_analysis.start_time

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
        'analysis_start_time': analysis_start_time,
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
      "identified_time": date,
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
      info['identified_time'] = suspect.identified_time
      info['urlsafe_key'] = suspect.key.urlsafe()
      builds = collections.defaultdict(lambda: collections.defaultdict(list))
      for build_id in suspect.builds:
        master, builder, build = build_id.split('/')
        builds[master][builder].append(int(build))
      info['builds'] = builds

  #print json.dumps(data, indent=2, sort_keys=True)
  #print '-' * 20, '%d culprits' % len(data), '-' * 20
  #import pdb; pdb.set_trace()
  return data


def _ComputeMetricDataOfCulpritForFlakes(start_date, end_date, page_size):
  """
  Output:
    "git_commit": {
      "analyses": [MasterFlakeAnalysis_ndb_key],
      "identified_time": date,
      "num_of_failures": 123,
      "occurrences": {
        "step: {
          "test": [("master", "builder", "build_number")],
        }
      },
    }
  """
  culprit_to_builds = _GetAllCulpritsForFlakeFailures(start_date, end_date, page_size)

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

  """
  Output:
    "git_commit": {
      "first_build_failure_time": datetime,
      "num_of_failures": 123,
      #"suspect_time": datetime,
      "analysis_start_time": datetime,
      "culprit_time": datetime,
      "compile_failure": False,
      "test_failure": False,
      "flake_failure": True,
    }
  """
  analysis_info = _GetAnalysisInfoForFlakeCulprits(culprit_to_builds)

  flake_culprits = []
  false_positives = []
  for git_hash in culprit_to_builds:
    if not culprit_info.get(git_hash):
      print '%s has no reverts' % git_hash
      false_positives.append({
          'failure_type': 'flake',
          'culprit': git_hash,
          'identified_time': culprit_to_builds[git_hash]['identified_time'],
          'num_of_failures': analysis_info[git_hash]['num_of_failures'],
          'urlsafe_key': culprit_to_builds[git_hash]['urlsafe_key'],
      })
      continue

    info = {
        'failure_type': 'flake',
        'culprit': git_hash,
        'identified_time': culprit_to_builds[git_hash]['identified_time'],
        'num_of_failures': analysis_info[git_hash]['num_of_failures'],
        'commit_ts': culprit_info[git_hash]['commit_timestamp'],
        'first_build_failure_ts': analysis_info[git_hash]['first_build_failure_time'],
        'first_analysis_start_ts': analysis_info[git_hash]['analysis_start_time'],
        'suspect_ts': None,
        'culprit_ts': analysis_info[git_hash]['culprit_time'],
        'first_revert_create_ts': culprit_info[git_hash]['first_revert_created_timestamp'],
        'first_revert_by': culprit_info[git_hash]['first_revert_by'],
        'revert_commit_ts': culprit_info[git_hash].get('revert_committed_timestamp'),
    }

    flake_culprits.append(info)

  return flake_culprits, false_positives


def _GetAnalysisInfoForFlakeCulprits(culprit_to_builds):
  """
  Output:
    "git_commit": {
      "first_build_failure_time": datetime,
      "num_of_failures": 123,
      #"suspect_time": datetime,
      "analysis_start_time": datetime,
      "culprit_time": datetime,
      "compile_failure": False,
      "test_failure": False,
      "flake_failure": True,
    }
  """
  data = collections.defaultdict(dict)
  NOW = datetime.datetime.now()
  for git_hash, info in culprit_to_builds.iteritems():
    analysis_info = {
      "num_of_failures": info["num_of_failures"],
      "compile_failure": False,
      "test_failure": False,
      "flake_failure": True,
    }
    analyses = ndb.get_multi(info['analysis_keys'])
    analysis_start_time = min(x.request_time for x in analyses)
    analysis_info['analysis_start_time'] = analysis_start_time
    culprit_time = min(x.end_time for x in analyses if x.end_time)  # TODO: fix timestamp
    analysis_info['culprit_time'] = culprit_time
    first_build_failure_time = NOW
    for analysis in analyses:
      _, build_info = build_util.GetBuildInfo(
          analysis.master_name, analysis.builder_name, analysis.build_number)
      if first_build_failure_time > build_info.build_end_time:
        first_build_failure_time = build_info.build_end_time
    analysis_info['first_build_failure_time'] = first_build_failure_time
    data[git_hash] = analysis_info

  return data


def _GetAllCulpritsForFlakeFailures(start_date, end_date, page_size):
  """
  Output:
    "git_commit": {
      "analysis_keys": [MasterFlakeAnalysis_ndb_key],
      "identified_time": date,
      "num_of_failures": 123,
      "occurrences": {
        "step: {
          "test": [("master", "builder", build_number)],
        }
      },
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
      keys = [ndb.Key(urlsafe=s) for s in suspect.flake_analysis_urlsafe_keys]
      keys = [k for k in keys if k.id() == 1]  # Exclude rerun of analyses.
      if not keys:
        continue

      info = data[suspect.revision]
      info['analysis_keys'] = keys
      info['identified_time'] = suspect.identified_time
      info['urlsafe_key'] = suspect.key.urlsafe()

      occurrences = collections.defaultdict(lambda: collections.defaultdict(list))
      for k in keys:
        parts = k.parent().id().split('/')
        test_name = base64.urlsafe_b64decode(parts[-1])
        build_number = int(parts[2])
        occurrences[parts[3]][test_name].append((parts[0], parts[1], build_number))
      info['occurrences'] = occurrences
      info['num_of_failures'] = len(keys)

  return data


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

  compile_test_culprits, compile_test_false_positives = _ComputeMetricDataOfCulpritForTestCompileFailures(
      options.start_date, options.end_date, options.page_size)
  flake_culprits, flake_false_positives = _ComputeMetricDataOfCulpritForFlakes(
      options.start_date, options.end_date, options.page_size)

  all_culprits = compile_test_culprits + flake_culprits
  for info in all_culprits:
    info['identify_ts'] = min(
        [t for t in [info['suspect_ts'], info.get('identified_time'),info['culprit_ts'], info['first_revert_create_ts']] if t]
     or [None])

    if info['first_revert_by'].startswith('findit-for-me@'):
      info['manual_culprit_ts'] = None
      info['auto_revert_ts'] = info['first_revert_create_ts']
    else:
      info['manual_culprit_ts'] = info['first_revert_create_ts']
      info['auto_revert_ts'] = None

    for key in info:
      if isinstance(info[key], datetime.datetime):
        info[key] = time_util.FormatDatetime(info[key], '%Y-%m-%d %H:%M:%S')

  # TODO: sort culprits.
  all_culprits.sort(key=lambda x: x['identified_time'])

  all_false_positives = compile_test_false_positives + flake_false_positives
  for info in all_false_positives:
    for key in info:
      if isinstance(info[key], datetime.datetime):
        info[key] = time_util.FormatDatetime(info[key], '%Y-%m-%d %H:%M:%S')
  all_false_positives.sort(key=lambda x: x['identified_time'])

  file_suffix = '%s-%s' % (
      time_util.FormatDatetime(options.start_date, '%Y-%m-%d'),
      time_util.FormatDatetime(options.end_date, '%Y-%m-%d'))
  with open('/tmp/findit.true_positives_%s.csv' % file_suffix, 'w') as f:
    field_names = [
        'identified_time',
        'failure_type',
        'culprit',
        'num_of_failures',
        'commit_ts',
        'first_build_failure_ts',
        'first_analysis_start_ts',
        'suspect_ts',
        'culprit_ts',
        'manual_culprit_ts',
        'identify_ts',
        'auto_revert_ts',
        'first_revert_create_ts',
        'first_revert_by',
        'revert_commit_ts',
    ]
    writer = csv.DictWriter(f, fieldnames=field_names)
    writer.writeheader()
    writer.writerows(all_culprits)

  with open('/tmp/findit.false_positives_%s.csv' % file_suffix, 'w') as f:
    field_names = [
        'identified_time',
        'failure_type',
        'culprit',
        'num_of_failures',
        'urlsafe_key',
    ]
    writer = csv.DictWriter(f, fieldnames=field_names)
    writer.writeheader()
    writer.writerows(all_false_positives)
