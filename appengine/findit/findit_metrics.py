# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Calculates detection rate on reliable failures at step level.

The criteria would be:
1. failure type: compile or test.
2. result type: suspects/culprits, flakiness, not_found, not_support, error.

To deduplicate, we should only check analysis of first failures.

I will not group the same steps/tests because we are not always have enough
information to do that. For example, Findit doesn't support webkit_tests and
doesn't have failed tests info for this step, so if group by step name, we will
only get one unsupported failures in metrics but in fact there should be plenty.
"""

# pylint: disable=line-too-long, redefined-outer-name

import datetime
import json
import os
import sys

_REMOTE_API_DIR = os.path.join(os.path.dirname(__file__), os.path.pardir)
sys.path.insert(1, _REMOTE_API_DIR)

from local_libs import remote_api

from google.appengine.ext import ndb

from model.wf_analysis import WfAnalysis
from model.wf_swarming_task import WfSwarmingTask
from model.wf_try_job import WfTryJob
from model.wf_suspected_cl import WfSuspectedCL
from model.flake.analysis.flake_culprit import FlakeCulprit
from model.flake.analysis.master_flake_analysis import MasterFlakeAnalysis
from waterfall import build_util
from infra_api_clients.codereview.gerrit import Gerrit
from google.appengine.api import urlfetch

_CODEREVIEW = Gerrit('chromium-review.googlesource.com')


class Result(object):

  def __init__(self, step, tname):
    self.step_name = step
    self.test_name = tname
    self.failure_type = None
    self.culprits = None
    self.is_flaky = False
    self.is_supported = True
    self.error = False
    self.build_keys = None
    self.culprits = []
    self.build_keys = []

  def ToDict(self):
    return {
        'step_name': self.step_name,
        'test_name': self.test_name,
        'failure_type': self.failure_type,
        'culprits': self.culprits,
        'is_flaky': self.is_flaky,
        'is_supported': self.is_supported,
        'error': self.error,
        'build_keys': self.build_keys
    }


def _CheckIfTestFlaky(master, builder, build, step, checked_test_name):
  task = WfSwarmingTask.Get(master, builder, build, step)
  if task and task.classified_tests:
    return checked_test_name in task.classified_tests.get('flaky_tests', [])
  return False


def _CreateResult(step, checked_test_name, culprit):
  new_result = Result(step, checked_test_name)
  new_result.culprits.append({
      'repo_name': culprit.get('repo_name'),
      'revision': culprit.get('revision')
  })
  return new_result


def _GetCompileTryJobCulprit(compile_try_job):
  compile_culprits = None

  if not compile_try_job:
    return compile_culprits

  try_job_result = (
      compile_try_job.compile_results[-1]
      if compile_try_job.compile_results else {})

  compile_culprits = try_job_result.get('culprit', {}).get('compile')
  if not compile_culprits:
    return culprits

  return _CreateResult('compile', None, compile_culprits)


def _GetTestTryJobCulprit(test_try_job, step):
  test_try_job_culprits = {}

  if not test_try_job:
    return test_try_job_culprits

  try_job_result = (
      test_try_job.test_results[-1] if test_try_job.test_results else {})

  step_culprit = try_job_result.get('culprit', {}).get(step)
  if not step_culprit:
    return step_culprit

  if step_culprit.get('tests'):
    for _, test_culprit in step_culprit.iteritems():
      test_try_job_culprits[test_name] = _CreateResult(step_name, test_name,
                                                       test_culprit)

  return test_try_job_culprits


def _AddSuspectedCLs(updated_result, suspected_cls):
  for cl in suspected_cls:
    updated_result.culprits.append({
        'repo_name': cl['repo_name'],
        'revision': cl['revision']
    })


def _PrintResults(results):
  for res in results:
    print json.dumps(res.ToDict(), indent=2)


def _ResultPercentage(num, total):
  return float(num) * 100 / total if total else -1


def _CalculateDetectionRate(results):
  with_culprits = []
  flaky = []
  not_support = []
  errored_out = []
  not_found = []

  for res in results:
    if not res.is_supported:
      not_support.append(res)
    elif res.is_flaky:
      flaky.append(res)
    elif res.culprits:
      with_culprits.append(res)
    elif res.error:
      errored_out.append(res)
    else:
      not_found.append(res)

  num_total = len(results)
  num_with_culprit = len(with_culprits)
  num_flaky = len(flaky)
  num_not_support = len(not_support)
  num_errored_out = len(errored_out)
  num_not_found = len(not_found)

  print '----------------Total failures:', num_total
  print '----------------Findit found suspects or culprits:', num_with_culprit
  print 'percentage: %.2f%%' % _ResultPercentage(num_with_culprit, num_total)
  # _PrintResults(with_culprits)

  print '\n----------------Findit identified flaky failures:', num_flaky
  print 'percentage: %.2f%%' % _ResultPercentage(num_flaky, num_total)
  # _PrintResults(flaky)

  print '\n----------------Not supported by Findit:', num_not_support
  print 'percentage: %.2f%%' % _ResultPercentage(num_not_support, num_total)
  # _PrintResults(not_support)

  print '\n----------------Findit encountered an error:', num_errored_out
  print 'percentage: %.2f%%' % _ResultPercentage(num_errored_out, num_total)
  # _PrintResults(errored_out)

  print '\n----------------Findit couldn\'t provide any info:', num_not_found
  print 'percentage: %.2f%%' % _ResultPercentage(num_not_found, num_total)
  # _PrintResults(not_found)


def _GetChangeIdForRevision(revision):
  url = "https://chromium.googlesource.com/chromium/src/+/" + revision + "?format=JSON"
  result = urlfetch.fetch(url)
  content = result.content
  # Need to do this because the JSON returned is broken
  begin_index = content.index("Change-Id:") + 11
  content = content[begin_index:]
  end_index = content.index("\\")
  return content[0:end_index]


def print_list(l):
  print('\n'.join(map(str, l)))


if __name__ == '__main__':
  # Set up the Remote API to use services on the live App Engine.
  remote_api.EnableRemoteApi(app_id='findit-for-me')

  start = datetime.datetime(2019, 10, 1, 0, 0, 0)
  end = datetime.datetime(2019, 11, 1, 0, 0, 0)

  # Getting the list of flake analysis
  # cursor = None
  # more = True
  # num_analysis_run = 0
  # while more:
  #   list_flake_analysis, cursor, more = MasterFlakeAnalysis.query(ndb.AND(MasterFlakeAnalysis.request_time >= start,
  #               MasterFlakeAnalysis.request_time < end)).fetch_page(
  #                   100, start_cursor=cursor)
  #   num_analysis_run += len(list_flake_analysis)
  # print("Number of flake analysis run: %d" % num_analysis_run)

  #Getting the list of flake analysis culprit
  # cursor = None
  # more = True
  # num_culprit_found = 0
  # num_cl_really_reverted = 0
  # list_cl_findit_commented_on = []
  # list_cl_findit_create_revert_for = []
  # list_cl_findit_helped_reverted = []
  # list_cl_commented_wrongly = []

  # while more:
  #   list_flake_culprit, cursor, more = FlakeCulprit.query(
  #       ndb.AND(FlakeCulprit.identified_time >= start,
  #               FlakeCulprit.identified_time < end)).fetch_page(
  #                   100, start_cursor=cursor)
  #   for flake_culprit in list_flake_culprit:
  #     num_culprit_found += 1
  #     change_id = flake_culprit.url.rsplit('/', 1)[1]
  #     cl = _CODEREVIEW.GetClDetails(change_id)
  #     cr_notification_time = flake_culprit.cr_notification_time
  #     sheriff_action_time = flake_culprit.sheriff_action_time
  #     if flake_culprit.revert_cl:
  #       # print("found revert cl: " + flake_culprit.revert_cl.revert_cl_url)
  #       list_cl_findit_create_revert_for.append(flake_culprit.url)
  #     if cl.reverts:
  #       num_cl_really_reverted += 1
  #       print("CL " + flake_culprit.url + " was reverted")
  #       revert_time = cl.reverts[0].timestamp
  #       if cr_notification_time and cr_notification_time< revert_time and not flake_culprit.revert_cl:
  #         list_cl_findit_helped_reverted.append(flake_culprit.url)
  #     if cr_notification_time:
  #       list_cl_findit_commented_on.append(flake_culprit.url)
  #       if not cl.reverts:
  #         list_cl_commented_wrongly.append(flake_culprit.url)

  # print("Number of culprit CL found: %d" % num_culprit_found)
  # print("Number of reverted CL created: %d" % len(list_cl_findit_create_revert_for))
  # print("Number of culprit CL reverted: %d" % num_cl_really_reverted)
  # print("Number of culprit CL (no matter correct or not) that Findit has commented %d" % len(list_cl_findit_commented_on))
  # print("Number of culprit CL reverted by sheriffs with the help of findit %d" % len(list_cl_findit_helped_reverted))
  # print("List of CLs Findit create revert for")
  # print_list(list_cl_findit_create_revert_for)
  # print("List of CLs Findit commented on")
  # print_list(list_cl_findit_commented_on)
  # print("List of CLs reverted by the help of Findit comment")
  # print_list(list_cl_findit_helped_reverted)
  # print("Number of CLs Findit wrongly commented on: %d" % len(list_cl_commented_wrongly))
  # print_list(list_cl_commented_wrongly)

  # Getting list of suspected CL
  cursor = None
  more = True
  num_suspected_cl_compile = 0
  num_suspected_cl_test = 0
  list_reverted_cl_by_sheriff_compile = []
  list_reverted_cl_by_sheriff_test = []
  list_reverted_cl_by_findit_compile = []
  list_reverted_cl_by_findit_test = []
  list_cl_findit_commented_on_compile = []
  list_cl_findit_create_revert_for_compile = []
  list_cl_findit_helped_reverted_compile = []
  list_cl_sheriff_reverted_compile = []
  list_cl_findit_commented_on_test = []
  list_cl_findit_create_revert_for_test = []
  list_cl_findit_helped_reverted_test = []
  list_cl_sheriff_reverted_test = []
  list_cl_commented_wrongly_compile = []
  list_cl_commented_wrongly_test = []
  list_change_id = {}

  while more:
    list_suspected_cls, cursor, more = WfSuspectedCL.query(
        ndb.AND(WfSuspectedCL.identified_time >= start,
                WfSuspectedCL.identified_time < end)).fetch_page(
                    100, start_cursor=cursor)
    for suspected_cl in list_suspected_cls:

      failure_type = suspected_cl.failure_type
      # print ("Suspected CL revison = " + suspected_cl.revision)
      change_id = _GetChangeIdForRevision(suspected_cl.revision)

      if change_id in list_change_id:
        print("Change id %s is duplicated " % change_id)
        list_change_id[change_id].append(suspected_cl.revision)
        print_list(list_change_id[change_id])
        continue
      list_change_id[change_id] = [suspected_cl.revision]

      # print ("Change ID = " + change_id)
      cl = _CODEREVIEW.GetClDetails(change_id)
      cr_notification_time = suspected_cl.cr_notification_time
      cl_url = "https://chromium-review.googlesource.com/q/" + change_id
      if 0x08 in failure_type:
        # print("found suspected cl for compile: " + suspected_cl.revision)
        num_suspected_cl_compile += 1
      if 0x10 in failure_type:
        # print("found suspected cl for test: " + suspected_cl.revision)
        num_suspected_cl_test += 1
      if suspected_cl.revert_cl:
        # print("Findit created this revert CL: " + suspected_cl.revert_cl.revert_cl_url)
        if 0x08 in failure_type:
          list_cl_findit_create_revert_for_compile.append(cl_url)
        if 0x10 in failure_type:
          list_cl_findit_create_revert_for_test.append(cl_url)

      # If CL got reverts, find out if it was reverted by sheriffs or tests
      if cl.reverts:
        # print("We found out that culprit CL: " + suspected_cl.revision + " has been reverted")
        revert_time = cl.reverts[0].timestamp

        if 0x08 in failure_type:
          if suspected_cl.revert_cl:
            list_reverted_cl_by_findit_compile.append(cl_url)
          else:
            list_reverted_cl_by_sheriff_compile.append(cl_url)
          if cr_notification_time and cr_notification_time < revert_time and not suspected_cl.revert_cl:
            list_cl_findit_helped_reverted_compile.append(cl_url)

        if 0x10 in failure_type:
          if suspected_cl.revert_cl:
            list_reverted_cl_by_findit_test.append(cl_url)
          else:
            list_reverted_cl_by_sheriff_test.append(cl_url)
          if cr_notification_time and cr_notification_time < revert_time and not suspected_cl.revert_cl:
            list_cl_findit_helped_reverted_test.append(cl_url)

      # Find out findit has commented on which CL
      if cr_notification_time:
        if 0x08 in failure_type:
          list_cl_findit_commented_on_compile.append(cl_url)
          if not cl.reverts:
            list_cl_commented_wrongly_compile.append(cl_url)

        if 0x10 in failure_type:
          list_cl_findit_commented_on_test.append(cl_url)
          if not cl.reverts:
            list_cl_commented_wrongly_test.append(cl_url)

  for k, v in list_change_id.items():
    if len(v) > 1:
      print("Change id: " + k)
      print_list(v)

  # #Compile
  print("Number of culprit CL found for compile: %d" % num_suspected_cl_compile)
  print("Number of revert CL created by Findit for compile: %d" %
        len(list_cl_findit_create_revert_for_compile))

  print("Number of culprit CL Findit has commented on for compile: %d" %
        len(list_cl_findit_commented_on_compile))
  print_list(list_cl_findit_commented_on_compile)

  print("Number of culprit CL having been reverted for compile by findit: %d" %
        len(list_reverted_cl_by_findit_compile))
  print_list(list_reverted_cl_by_findit_compile)

  print(
      "Number of culprit CL having been reverted for compile by sheriffs: %d" %
      len(list_reverted_cl_by_sheriff_compile))
  print_list(list_reverted_cl_by_sheriff_compile)

  print(
      "Number of culprit CL reverted by sheriffs with the help of findit for compile %d"
      % len(list_cl_findit_helped_reverted_compile))
  print_list(list_cl_findit_helped_reverted_compile)

  print("Number of CLs Findit wrongly commented on for compile: %d" %
        len(list_cl_commented_wrongly_compile))
  print_list(list_cl_commented_wrongly_compile)

  # #Test
  print("Number of culprit CL found for test: %d" % num_suspected_cl_test)
  print("Number of revert CL created by Findit for test: %d" %
        len(list_cl_findit_create_revert_for_test))

  print("Number of culprit CL Findit has commented on for test: %d" %
        len(list_cl_findit_commented_on_test))
  print_list(list_cl_findit_commented_on_test)

  print("Number of culprit CL having been reverted for test by findit: %d" %
        len(list_reverted_cl_by_findit_test))
  print_list(list_reverted_cl_by_findit_test)

  print("Number of culprit CL having been reverted for test by sheriffs: %d" %
        len(list_reverted_cl_by_sheriff_test))
  print_list(list_reverted_cl_by_sheriff_test)

  print(
      "Number of culprit CL reverted by sheriffs with the help of findit for test %d"
      % len(list_cl_findit_helped_reverted_test))
  print_list(list_cl_findit_helped_reverted_test)

  print("Number of CLs Findit wrongly commented on for test: %d" %
        len(list_cl_commented_wrongly_test))
  print_list(list_cl_commented_wrongly_test)

  # Getting the list from WfAnalyses
  # cursor = None
  # more = True

  # test_results = []
  # compile_results = []

  # while more:
  #   analyses, cursor, more = WfAnalysis.query(
  #       ndb.AND(WfAnalysis.build_start_time >= start,
  #               WfAnalysis.build_start_time < end)).fetch_page(
  #                   100, start_cursor=cursor)

  #   for analysis in analyses:
  #     if not analysis.completed or not analysis.result:
  #       continue

  #     build_key = analysis.key.pairs()[0][1]
  #     print "Processing build: " + build_key
  #     master_name, builder_name, build_number = (
  #       WfAnalysis.GetBuildInfoFromBuildKey(build_key)
  #     )
  #     build_number = int(build_number)

  #     try_job = WfTryJob.Get(master_name, builder_name, build_number)

  #     for failure in analysis.result.get('failures', {}):

  #       result = None
  #       step_name = failure['step_name']
  #       culprits = _GetTestTryJobCulprit(try_job, step_name)
  #       if failure.get('tests'):
  #         for test in failure['tests']:
  #           if test['first_failure'] != build_number:
  #             # Not first time failure.
  #             continue

  #           test_name = test['test_name']

  #           result = Result(step_name, test_name)
  #           result.is_supported = failure.get('supported', True)
  #           result.error = analysis.failed
  #           result.build_keys.append(build_key)
  #           test_results.append(result)

  #           result.is_flaky = _CheckIfTestFlaky(
  #               master_name, builder_name, build_number, step_name, test_name)
  #           if result.is_flaky:
  #             continue

  #           # Adds suspected CLs found by heuristic analysis.
  #           _AddSuspectedCLs(result, test['suspected_cls'])

  #           # Adds culprits found by try job.
  #           if culprits and culprits.get(test_name):
  #             result.culprits.extend(culprits[test_name].culprits)

  #       else:
  #         if failure['first_failure'] != build_number:
  #           # Not first time failure.
  #           continue
  #         if step_name.lower() == 'compile':
  #           result = _GetCompileTryJobCulprit(try_job)
  #         if not result:
  #           result = Result(step_name, None)
  #           result.is_supported = failure.get('supported', True)
  #         result.build_keys.append(build_key)
  #         result.error = analysis.failed
  #         _AddSuspectedCLs(result, failure['suspected_cls'])
  #         if step_name.lower() == 'compile':
  #           compile_results.append(result)
  #         else:
  #           test_results.append(result)

  # print '************* Compile ****************'
  # _CalculateDetectionRate(compile_results)
  # print
  # print '************* Test ****************'
  # _CalculateDetectionRate(test_results)
