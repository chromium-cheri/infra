# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import datetime
import mock

from common.waterfall import failure_type
from libs import time_util
from libs.list_of_basestring import ListOfBasestring
from model.wf_suspected_cl import WfSuspectedCL
from services import git
from services.parameters import CulpritActionParameters
from services.parameters import CulpritKeyAndResponsibleFailures
from services.test_failure import test_culprit_action
from waterfall import waterfall_config
from waterfall.test import wf_testcase


class TestCulpritActionTest(wf_testcase.WaterfallTestCase):

  def setUp(self):
    super(TestCulpritActionTest, self).setUp()

    repo_name = 'chromium'
    revision = 'rev1'

    culprit_key = WfSuspectedCL.Create(repo_name, revision, 100).put().urlsafe()

    culprit_dict = {
        'key': culprit_key,
        'failures': {
            's1': ['s1_t1', 's2_t2'],
            's2': ['s2_t1']
        }
    }
    self.culprit = CulpritKeyAndResponsibleFailures.FromSerializable(
        culprit_dict)

    heuristic_cls = ListOfBasestring()
    heuristic_cls.append(culprit_key)

    parameters_dict = {
        'build_key': {
            'master_name': 'm',
            'builder_name': 'b',
            'build_number': 123
        },
        'culprits': {
            'rev1': self.culprit.ToSerializable()
        },
        'heuristic_cls': heuristic_cls
    }
    self.parameters = CulpritActionParameters.FromSerializable(parameters_dict)

  def testCulpritIsNotSuspect(self):
    parameters_dict = {
        'build_key': {
            'master_name': 'm',
            'builder_name': 'b',
            'build_number': 123
        },
        'culprits': {
            'rev1': self.culprit.ToSerializable()
        },
        'heuristic_cls': []
    }
    parameters = CulpritActionParameters.FromSerializable(parameters_dict)
    self.assertFalse(
        test_culprit_action.CanAutoCreateRevert(self.culprit, parameters, {}))

  @mock.patch.object(
      test_culprit_action,
      '_DoFailuresCausedByCulpritStillFail',
      return_value=False)
  def testTestsStopFailing(self, _):
    repo_name = 'chromium'
    revision = 'rev1'

    culprit = WfSuspectedCL.Create(repo_name, revision, 123)
    culprit.put()

    self.assertFalse(
        test_culprit_action.CanAutoCreateRevert(self.culprit, self.parameters,
                                                {}))

  @mock.patch.object(
      test_culprit_action,
      '_DoFailuresCausedByCulpritStillFail',
      return_value=True)
  @mock.patch.object(waterfall_config, 'GetActionSettings', return_value={})
  def testRevertTurnedOff(self, *_):
    self.assertFalse(
        test_culprit_action.CanAutoCreateRevert(self.culprit, self.parameters,
                                                {}))

  @mock.patch.object(
      test_culprit_action,
      '_DoFailuresCausedByCulpritStillFail',
      return_value=True)
  @mock.patch.object(
      test_culprit_action, '_GetDailyNumberOfRevertedCulprits', return_value=10)
  def testAutoRevertExceedsLimit(self, *_):
    repo_name = 'chromium'
    revision = 'rev1'

    culprit = WfSuspectedCL.Create(repo_name, revision, 123)
    culprit.put()

    self.assertFalse(
        test_culprit_action.CanAutoCreateRevert(self.culprit, self.parameters,
                                                {}))

  @mock.patch.object(
      time_util, 'GetUTCNow', return_value=datetime(2018, 2, 14, 16, 0, 0))
  def testCanAutoCreateRevert(self, _):
    repo_name = 'chromium'
    revision = 'rev1'

    culprit = WfSuspectedCL.Create(repo_name, revision, 123)
    culprit.failure_type.append(failure_type.TEST)
    culprit.revert_created_time = datetime(2018, 2, 14, 12, 0, 0)
    culprit.put()
    culprit_dict = {
        'key': culprit.key.urlsafe(),
        'failures': {
            's1': ['s1_t1', 's2_t2'],
            's2': ['s2_t1']
        }
    }
    culprit_obj = CulpritKeyAndResponsibleFailures.FromSerializable(
        culprit_dict)

    heuristic_cls = ListOfBasestring()
    heuristic_cls.append(culprit.key.urlsafe())

    parameters_dict = {
        'build_key': {
            'master_name': 'm',
            'builder_name': 'b',
            'build_number': 123
        },
        'culprits': {
            'rev1': {
                'key': culprit.key.urlsafe(),
                'failures': {}
            }
        },
        'heuristic_cls': heuristic_cls
    }

    parameters = CulpritActionParameters.FromSerializable(parameters_dict)
    continuous_failures_in_builds = {
        124: {
            's1': ['s1_t1', 's2_t2'],
            's2': ['s2_t1']
        }
    }

    self.assertTrue(
        test_culprit_action.CanAutoCreateRevert(culprit_obj, parameters,
                                                continuous_failures_in_builds))

  @mock.patch.object(
      waterfall_config,
      'GetActionSettings',
      return_value={'auto_commit_revert_test': False})
  def testCanNotCommitRevertFeatureIsOff(self, _):
    self.assertFalse(test_culprit_action.CanAutoCommitRevertByFindit())

  @mock.patch.object(
      test_culprit_action, '_GetDailyNumberOfCommits', return_value=10)
  def testCannotCommitRevertFeatureCommitExceeds(self, _):
    self.assertFalse(test_culprit_action.CanAutoCommitRevertByFindit())

  @mock.patch.object(
      time_util, 'GetUTCNow', return_value=datetime(2018, 2, 14, 16, 0, 0))
  def testCanAutoCommitRevertByFindit(self, _):
    repo_name = 'chromium'
    revision = 'rev1'

    culprit = WfSuspectedCL.Create(repo_name, revision, 123)
    culprit.failure_type.append(failure_type.TEST)
    culprit.revert_committed_time = datetime(2018, 2, 14, 12, 0, 0)
    culprit.put()

    self.assertTrue(test_culprit_action.CanAutoCommitRevertByFindit())

  def testDoFailuresCausedByCulpritStillFailStepNotFail(self):
    failures_caused_by_culprit = {'s1': ['s1_t1']}
    continuous_failures_in_builds = {123: {}}
    self.assertFalse(
        test_culprit_action._DoFailuresCausedByCulpritStillFail(
            failures_caused_by_culprit, continuous_failures_in_builds))

  def testDoFailuresCausedByCulpritStillFailTestNotFail(self):
    failures_caused_by_culprit = {'s1': ['s1_t1']}
    continuous_failures_in_builds = {123: {'s1': ['s1_t2']}}
    self.assertFalse(
        test_culprit_action._DoFailuresCausedByCulpritStillFail(
            failures_caused_by_culprit, continuous_failures_in_builds))
