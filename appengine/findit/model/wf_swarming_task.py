# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from collections import defaultdict

from google.appengine.ext import ndb

from libs import time_util
from model.base_build_model import BaseBuildModel
from model.base_swarming_task import BaseSwarmingTask


class WfSwarmingTask(BaseBuildModel, BaseSwarmingTask):
  """Represents a swarming task for a failed step.

  'Wf' is short for waterfall.
  """

  def _GetClassifiedTestsFromLegacyTestStatuses(self):
    """Classification of tests into lists of reliable and flaky tests from
      legacy test statuses.

    example legacy test statuses:
        {
        'test1': {
            'total_run': 2,
            'SUCCESS': 2
        },
        'test2': {
            'total_run': 4,
            'SUCCESS': 2,
            'FAILURE': 2
        },
        'test3': {
            'total_run': 6,
            'FAILURE': 6
        },
        'test4': {
            'total_run': 6,
            'SKIPPED': 6
        },
        'test5': {
            'total_run': 6,
            'UNKNOWN': 6
        }
    }

    example classified tests:
    {
        'flaky_tests': ['test1', 'test2'],
        'reliable_tests': ['test3', 'test4'],
        'unknown_tests': ['test5']
    }
    """
    tests = defaultdict(list)
    for test_name, test_statuses in self.tests_statuses.iteritems():
      if test_statuses.get('SUCCESS'):  # Test passed for some runs, flaky.
        tests['flaky_tests'].append(test_name)
      elif test_statuses.get('UNKNOWN'):
        tests['unknown_tests'].append(test_name)
      else:
        # Here we consider a 'non-flaky' test to be 'reliable'.
        # If the test is 'SKIPPED', there should be failure in its dependency,
        # consider it to be failed as well.
        # TODO(chanli): Check more test statuses.
        tests['reliable_tests'].append(test_name)
    return tests

  @property
  def classified_tests(self):
    """Classification of tests into lists of reliable and flaky tests.

    The swarming task is for deflake purpose, meaning Findit runs the task on
    failed tests that it finds on waterfall.

    So the classification should be:
      * Flaky failure: Any test run succeeded or resulted in an expected status.
      * Unknown failure: Test is not flaku, and any test run ended with an
        unknown status.
      * Reliable failure: All test runs failed or skipped unexpectedly.

    example legacy test statuses:
        {
        'version': 2,
        'test1': {
            'total_run': 1,
            'num_expected_results': 1,
            'num_unexpected_results': 0,
            'results': {
                'passes': {
                    'SUCCESS': 1
                },
                'failures': {},
                'skips': {},
                'unknowns': {}
            }
        },
        'test2': {
            'total_run': 1,
            'num_expected_results': 0,
            'num_unexpected_results': 1,
            'results': {
                'passes': {},
                'failures': {},
                'skips': {},
                'unknowns': {
                    'UNKNOWN': 1
                }
            }
        },
        'test3': {
            'total_run': 1,
            'num_expected_results': 0,
            'num_unexpected_results': 1,
            'results': {
                'passes': {},
                'failures': {
                    'FAIL': 1
                },
                'skips': {},
                'unknowns': {}
            }
        }
    }

    example classified tests:
    {
        'flaky_tests': ['test1'],
        'reliable_tests': ['test3'],
        'unknown_tests': ['test2']
    }
    """
    if not all(
        test_statuses.get('results')
        for test_statuses in self.tests_statuses.values()):
      return self._GetClassifiedTestsFromLegacyTestStatuses()

    tests = defaultdict(list)
    for test_name, test_statuses in self.tests_statuses.iteritems():
      results = test_statuses['results']
      if ((test_statuses.get('num_expected_results') or 0) > 0 or
          results.get('passes')):
        # There are expected or successful runs for a test that failed on
        # waterfall, classifies the test as a flake.
        tests['flaky_tests'].append(test_name)
      elif results.get('unknowns'):
        tests['unknown_tests'].append(test_name)
      else:
        tests['reliable_tests'].append(test_name)
    return tests

  @property
  def reliable_tests(self):
    return self.classified_tests.get('reliable_tests', [])

  @property
  def flaky_tests(self):
    return self.classified_tests.get('flaky_tests', [])

  @ndb.ComputedProperty
  def step_name(self):
    return self.key.pairs()[1][1]

  @staticmethod
  def _CreateKey(master_name, builder_name, build_number,
                 step_name):  # pragma: no cover
    build_id = BaseBuildModel.CreateBuildId(master_name, builder_name,
                                            build_number)
    return ndb.Key('WfBuild', build_id, 'WfSwarmingTask', step_name)

  @staticmethod
  def Create(master_name, builder_name, build_number,
             step_name):  # pragma: no cover
    task = WfSwarmingTask(
        key=WfSwarmingTask._CreateKey(master_name, builder_name, build_number,
                                      step_name))
    task.parameters = task.parameters or {}
    task.tests_statuses = task.tests_statuses or {}
    task.requested_time = time_util.GetUTCNow()
    return task

  @staticmethod
  def Get(master_name, builder_name, build_number,
          step_name):  # pragma: no cover
    return WfSwarmingTask._CreateKey(master_name, builder_name, build_number,
                                     step_name).get()
