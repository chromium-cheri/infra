# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

###
import json
import re
import webtest

from model import wf_config
from google.appengine.api import users
###
import datetime
import mock
import webapp2
from libs import time_util
from model.wf_try_job import WfTryJob
from model.wf_try_job_data import WfTryJobData
from handlers import swarmbucket_performance
from testing_utils import testing


def _GenFakeBuildbucketResponse(master, builder):
  """Make a response object to trick _GetBotFromBuildbucketResponse."""
  result = {'bucket': master, 'tags': ['mock:Value', 'builder:' + builder]}
  return result


class SwarmbucketPerformanceTest(testing.AppengineTestCase):
  app_module = webapp2.WSGIApplication(
      [
          ('/swarmbucket_performance',
           swarmbucket_performance.SwarmbucketPerformance),
      ],
      debug=True)

  @mock.patch.object(
      swarmbucket_performance,
      "_GetStartEndDates",
      return_value=(datetime.datetime(2017, 1, 1, 0, 0, 0), datetime.datetime(
          2017, 1, 31, 0, 0, 0)))
  def testFindRecentSwarmbucketJobs(self, *_):
    builders = {'sm/sb': 'tm/tb'}
    irrelevant = WfTryJob.Create('m', 'b2', 1)
    irrelevant_run_1 = WfTryJobData.Create('ir1')
    irrelevant_run_1.last_buildbucket_response = _GenFakeBuildbucketResponse(
        'sm', 'sb2')
    irrelevant_run_1.created_time = datetime.datetime(2017, 1, 2, 0, 0, 0)
    irrelevant_run_1.try_job_key = irrelevant.key
    irrelevant_run_1.put()
    irrelevant.try_job_ids.append('ir1')
    irrelevant.put()

    relevant = WfTryJob.Create('m', 'b', 1)
    swarmbucket_run_1 = WfTryJobData.Create('sbr1')
    swarmbucket_run_1.last_buildbucket_response = _GenFakeBuildbucketResponse(
        'sm', 'sb')
    swarmbucket_run_1.created_time = datetime.datetime(2017, 1, 2, 0, 0, 0)
    swarmbucket_run_1.try_job_key = relevant.key
    swarmbucket_run_1.put()
    relevant.try_job_ids.append('sbr1')
    relevant.put()

    self.assertEqual([swarmbucket_run_1],
                     swarmbucket_performance._FindRecentSwarmbucketJobs(
                         None, None, builders))


  def testFindJobPairs(self):
    # We need one that has a match and one that doesnt
    # TryJobA has [swarmbucket, swarmbucket, buildbot]
    # TryjobB has [swarmbucket only]
    # it's easier to not mock GetBotFromBuildbucketResponse, instead craft a
    # fake response for each job.
    # Call with ([A[0], B[0])
    # assert we get [(A[0], A[2]), (B[0], None)]
    pass

  def testGetBotFromBuildbucketReponse(self):
    # Tag present. Ensure there are tags that are not
    # builders.
    # Exception raise if bucket is missing, if tags is missing and if builder
    # tag is missing.
    pass

  def testGetSwarmbucketBuilders(self):
    # Maybe mock FinditConfig?
    # Swarming and not buildbot
    # Buildbot and not swarming
    # Buildbot and swarming
    pass

  def testGetStartEndDates(self):
    # Normal
    start, end = swarmbucket_performance._GetStartEndDates(
        '2017-01-01', '2017-02-01')
    self.assertEqual(datetime.datetime(2017, 1, 1, 0, 0, 0), start)
    self.assertEqual(datetime.datetime(2017, 2, 1, 0, 0, 0), end)

    # Reversed
    start, end = swarmbucket_performance._GetStartEndDates(
        '2017-01-01', '2017-02-01')
    self.assertEqual(datetime.datetime(2017, 1, 1, 0, 0, 0), start)
    self.assertEqual(datetime.datetime(2017, 2, 1, 0, 0, 0), end)

    # The following sub cases should return the default (last 30 days)
    with mock.patch.object(
        time_util,
        "GetUTCNow",
        return_value=datetime.datetime(2017, 1, 31, 0, 0, 0)):
      # Bad format
      start, end = swarmbucket_performance._GetStartEndDates('2017-01-01', '1')
      self.assertEqual(datetime.datetime(2017, 1, 1, 0, 0, 0), start)
      self.assertEqual(datetime.datetime(2017, 1, 31, 0, 0, 0), end)

      # One date missing
      start, end = swarmbucket_performance._GetStartEndDates(None, '2017-01-01')
      self.assertEqual(datetime.datetime(2017, 1, 1, 0, 0, 0), start)
      self.assertEqual(datetime.datetime(2017, 1, 31, 0, 0, 0), end)

      # Neither date provided
      start, end = swarmbucket_performance._GetStartEndDates(None, None)
      self.assertEqual(datetime.datetime(2017, 1, 1, 0, 0, 0), start)
      self.assertEqual(datetime.datetime(2017, 1, 31, 0, 0, 0), end)

  def testHandler(self):
    #Use data from tryjob pairs
    pass
