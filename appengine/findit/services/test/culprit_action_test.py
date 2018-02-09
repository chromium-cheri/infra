# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock

from common import monitoring
from libs import analysis_status
from model.base_suspected_cl import RevertCL
from model.wf_suspected_cl import WfSuspectedCL
from services import ci_failure
from services import culprit_action
from services import gerrit
from services.parameters import BuildKey
from services.parameters import CLKey
from services.parameters import CreateRevertCLParameters
from services.parameters import CulpritActionParameters
from services.parameters import DictOfCLKeys
from services.parameters import ListOfCLKeys
from services.parameters import SubmitRevertCLParameters
from waterfall.test import wf_testcase


class CulpritActionTest(wf_testcase.WaterfallTestCase):

  @mock.patch.object(ci_failure, 'AnyNewBuildSucceeded', return_value=True)
  def testShouldNotTakeActionsOnCulpritIfBuildGreen(self, _):
    master_name = 'm'
    builder_name = 'b'
    build_number = 124
    cl_key = CLKey(repo_name='chromium', revision='r1')
    culprits = DictOfCLKeys()
    culprits['r1'] = cl_key
    parameters = CulpritActionParameters(
        build_key=BuildKey(
            master_name=master_name,
            builder_name=builder_name,
            build_number=build_number),
        culprits=culprits,
        heuristic_cls=ListOfCLKeys())
    self.assertFalse(culprit_action.ShouldTakeActionsOnCulprit(parameters))

  @mock.patch.object(ci_failure, 'AnyNewBuildSucceeded', return_value=False)
  def testShouldTakeActionsOnCulprit(self, _):
    master_name = 'm'
    builder_name = 'b'
    build_number = 124
    cl_key = CLKey(repo_name='chromium', revision='r1')
    culprits = DictOfCLKeys()
    culprits['r1'] = cl_key
    parameters = CulpritActionParameters(
        build_key=BuildKey(
            master_name=master_name,
            builder_name=builder_name,
            build_number=build_number),
        culprits=culprits,
        heuristic_cls=ListOfCLKeys())
    self.assertTrue(culprit_action.ShouldTakeActionsOnCulprit(parameters))

  def testShouldTakeActionsOnCulpritByPass(self):
    master_name = culprit_action._BYPASS_MASTER_NAME
    builder_name = 'b'
    build_number = 124
    parameters = CulpritActionParameters(
        build_key=BuildKey(
            master_name=master_name,
            builder_name=builder_name,
            build_number=build_number),
        culprits=DictOfCLKeys(),
        heuristic_cls=ListOfCLKeys())
    self.assertFalse(culprit_action.ShouldTakeActionsOnCulprit(parameters))

  def testShouldForceNofify(self):
    culprit_dict = {'repo_name': 'chromium', 'revision': 'rev1'}
    parameters_dict = {
        'build_key': {
            'master_name': 'm',
            'builder_name': 'b',
            'build_number': 123
        },
        'culprits': {
            'rev1': culprit_dict
        },
        'heuristic_cls': [culprit_dict]
    }
    self.assertTrue(
        culprit_action.ShouldForceNofify(
            CLKey.FromSerializable(culprit_dict),
            CulpritActionParameters.FromSerializable(parameters_dict)))

  def testRevertHasCompleted(self):
    repo_name = 'chromium'
    revision = 'rev1'
    parameters = CreateRevertCLParameters(
        cl_key=CLKey(repo_name=repo_name, revision=revision),
        build_id='build_id')
    pipeline_id = 'pipeline_id'

    culprit = WfSuspectedCL.Create(repo_name, revision, 123)
    culprit.revert_cl = RevertCL()
    culprit.revert_status = analysis_status.COMPLETED
    culprit.put()

    self.assertFalse(
        culprit_action.CanCreateRevertForCulprit(parameters, pipeline_id))

  def testRevertACulpritIsBeingReverted(self):
    repo_name = 'chromium'
    revision = 'rev1'
    parameters = CreateRevertCLParameters(
        cl_key=CLKey(repo_name=repo_name, revision=revision),
        build_id='build_id')
    pipeline_id = 'another_pipeline'

    culprit = WfSuspectedCL.Create(repo_name, revision, 123)
    culprit.revert_status = analysis_status.RUNNING
    culprit.revert_pipeline_id = 'pipeline_id'
    culprit.put()

    self.assertFalse(
        culprit_action.CanCreateRevertForCulprit(parameters, pipeline_id))

  def testCanCreateRevertForCulprit(self):
    repo_name = 'chromium'
    revision = 'rev1'
    parameters = CreateRevertCLParameters(
        cl_key=CLKey(repo_name=repo_name, revision=revision),
        build_id='build_id')
    pipeline_id = 'pipeline_id'

    culprit = WfSuspectedCL.Create(repo_name, revision, 123)
    culprit.revert_status = analysis_status.RUNNING
    culprit.put()

    self.assertTrue(
        culprit_action.CanCreateRevertForCulprit(parameters, pipeline_id))

  def testCanCommitRevert(self):
    repo_name = 'chromium'
    revision = 'rev1'
    parameters = SubmitRevertCLParameters(
        cl_key=CLKey(repo_name=repo_name, revision=revision), revert_status=1)
    pipeline_id = 'pipeline_id'

    culprit = WfSuspectedCL.Create(repo_name, revision, 123)
    culprit.revert_cl = RevertCL()
    culprit.revert_status = analysis_status.COMPLETED
    culprit.put()

    self.assertTrue(culprit_action.CanCommitRevert(parameters, pipeline_id))

  def testCannotCommitRevertByAnotherAnalysis(self):
    repo_name = 'chromium'
    revision = 'rev1'
    parameters = SubmitRevertCLParameters(
        cl_key=CLKey(repo_name=repo_name, revision=revision), revert_status=1)
    pipeline_id = 'another_pipeline'

    culprit = WfSuspectedCL.Create(repo_name, revision, 123)
    culprit.revert_cl = RevertCL()
    culprit.revert_status = analysis_status.COMPLETED
    culprit.revert_submission_status = analysis_status.RUNNING
    culprit.submit_revert_pipeline_id = 'pipeline_id'
    culprit.put()

    self.assertFalse(culprit_action.CanCommitRevert(parameters, pipeline_id))

  @mock.patch.object(monitoring.culprit_found, 'increment')
  def testMonitorCreateRevertActionCreated(self, mock_mo):
    culprit_action.MonitorCreateRevertAction('compile',
                                             gerrit.CREATED_BY_FINDIT)
    parameters = {'type': 'compile', 'action_taken': 'revert_created'}
    mock_mo.assert_called_once_with(parameters)

  @mock.patch.object(monitoring.culprit_found, 'increment')
  def testMonitorCreateRevertActionConfirmed(self, mock_mo):
    culprit_action.MonitorCreateRevertAction('compile',
                                             gerrit.CREATED_BY_SHERIFF)
    parameters = {'type': 'compile', 'action_taken': 'revert_confirmed'}
    mock_mo.assert_called_once_with(parameters)

  @mock.patch.object(monitoring.culprit_found, 'increment')
  def testMonitorCreateRevertActionSkipped(self, mock_mo):
    culprit_action.MonitorCreateRevertAction('compile', gerrit.SKIPPED)
    parameters = {'type': 'compile', 'action_taken': 'revert_skipped'}
    mock_mo.assert_called_once_with(parameters)

  @mock.patch.object(monitoring.culprit_found, 'increment')
  def testMonitorCreateRevertActionError(self, mock_mo):
    culprit_action.MonitorCreateRevertAction('compile', gerrit.ERROR)
    parameters = {'type': 'compile', 'action_taken': 'revert_status_error'}
    mock_mo.assert_called_once_with(parameters)

  @mock.patch.object(monitoring.culprit_found, 'increment')
  def testMonitorCommitActionSubmitted(self, mock_mo):
    culprit_action.MonitorCommitAction('compile', True)
    parameters = {'type': 'compile', 'action_taken': 'revert_committed'}
    mock_mo.assert_called_once_with(parameters)

  @mock.patch.object(monitoring.culprit_found, 'increment')
  def testMonitorCommitActionError(self, mock_mo):
    culprit_action.MonitorCommitAction('compile', False)
    parameters = {'type': 'compile', 'action_taken': 'commit_error'}
    mock_mo.assert_called_once_with(parameters)
