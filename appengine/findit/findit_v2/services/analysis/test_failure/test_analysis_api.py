# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Special logic of pre test analysis.

Build with test failures will be pre-processed to determine if a new analysis is
needed or not.
"""

from findit_v2.model import luci_build
from findit_v2.model.test_failure import TestFailure
from findit_v2.model.test_failure import TestFailureAnalysis
from findit_v2.model.test_failure import TestFailureGroup
from findit_v2.model.test_failure import TestFailureInRerunBuild
from findit_v2.services import projects
from findit_v2.services.analysis.analysis_api import AnalysisAPI
from findit_v2.services.failure_type import StepTypeEnum


class TestAnalysisAPI(AnalysisAPI):

  @property
  def step_type(self):
    return StepTypeEnum.TEST

  def GetMergedFailureKey(self, failure_entities, referred_build_id,
                          step_ui_name, atomic_failure):
    """Gets the key to the entity that a failure should merge into.

    Args:
      failure_entities(dict of list of failure entities): Contains failure
      entities that the current failure could potentially merge into. This dict
      could potentially be modified, if the referred build was not included
      before.
      referred_build_id(int): Id of current failure's first failed build or
        failure group.
      step_ui_name(str): Step name of current failure.
      atomic_failure(frozenset): Failed tests.
    """
    return TestFailure.GetMergedFailureKey(failure_entities, referred_build_id,
                                           step_ui_name, atomic_failure)

  def GetFailuresInBuild(self, project_api, build, failed_steps):
    """Gets detailed failure information from a build.

    Args:
      project_api (ProjectAPI): API for project specific logic.
      build (buildbucket build.proto): ALL info about the build.
      failed_steps (list of step proto): Info about failed steps in the build.
    """
    return project_api.GetTestFailures(build, failed_steps)

  def GetFailuresWithMatchingFailureGroups(self, context, build,
                                           first_failures_in_current_build):
    """Gets reusable failure groups for given failure(s).

    Args:
      context (findit_v2.services.context.Context): Scope of the analysis.
      build (buildbucket build.proto): ALL info about the build.
      first_failures_in_current_build (dict): A dict for failures that happened
        the first time in current build.
      {
        'failures': {
          'step': {
            'atomic_failures': [
              frozenset(['test1'])
            ],
            'last_passed_build': {
              'id': 8765432109,
              'number': 122,
              'commit_id': 'git_sha1'
            },
          },
        },
        'last_passed_build': {
          # In this build all the failures that happened in the build being
          # analyzed passed.
          'id': 8765432108,
          'number': 121,
          'commit_id': 'git_sha0'
        }
      }
    """
    luci_project = context.luci_project_name
    project_api = projects.GetProjectAPI(luci_project)
    assert project_api, 'Unsupported project {}'.format(luci_project)

    return project_api.GetFailuresWithMatchingTestFailureGroups(
        context, build, first_failures_in_current_build)

  def CreateFailure(self, failed_build_key, step_ui_name, first_failed_build_id,
                    last_passed_build_id, merged_failure_key, atomic_failure,
                    properties):
    """Creates a TestFailure entity.
  
    Args:
      failed_build_key (LuciFailedBuild Key)
      step_ui_name (str): Name of the failed step.
      first_failed_build_id (int): Id of the build that such failure first time
        happened.
      last_passed_build_id (int): Id of the build that such test passed.
      merged_failure_key (TestFailure Key): Key to the TestFailure this
        failure entity should merge into.
      atomic_failure (frozenset): frozenset containing name of the test.
      properties (dict): Arbitrary properties about the failure.
    """
    return TestFailure.Create(
        failed_build_key=failed_build_key,
        step_ui_name=step_ui_name,
        test=next(iter(atomic_failure))
        if atomic_failure and len(atomic_failure) == 1 else None,
        first_failed_build_id=first_failed_build_id,
        last_passed_build_id=last_passed_build_id,
        # Default to first_failed_build_id, will be updated later if matching
        # group exists.
        failure_group_build_id=first_failed_build_id,
        merged_failure_key=merged_failure_key,
        properties=properties)

  def GetFailureEntitiesForABuild(self, build):
    build_entity = luci_build.LuciFailedBuild.get_by_id(build.id)
    assert build_entity, 'No LuciFailedBuild entity for build {}'.format(
        build.id)

    test_failure_entities = TestFailure.query(ancestor=build_entity.key).fetch()
    assert test_failure_entities, (
        'No test failure saved in datastore for build {}'.format(build.id))
    return test_failure_entities

  def CreateAndSaveFailureGroup(
      self, context, build, test_failure_keys, last_passed_gitiles_id,
      last_passed_commit_position, first_failed_commit_position):
    group_entity = TestFailureGroup.Create(
        luci_project=context.luci_project_name,
        luci_bucket=build.builder.bucket,
        build_id=build.id,
        gitiles_host=context.gitiles_host,
        gitiles_project=context.gitiles_project,
        gitiles_ref=context.gitiles_ref,
        last_passed_gitiles_id=last_passed_gitiles_id,
        last_passed_commit_position=last_passed_commit_position,
        first_failed_gitiles_id=context.gitiles_id,
        first_failed_commit_position=first_failed_commit_position,
        test_failure_keys=test_failure_keys)
    group_entity.put()

  def CreateAndSaveFailureAnalysis(
      self, luci_project, context, build, last_passed_gitiles_id,
      last_passed_commit_position, first_failed_commit_position,
      rerun_builder_id, test_failure_keys):
    analysis = TestFailureAnalysis.Create(
        luci_project=luci_project,
        luci_bucket=build.builder.bucket,
        luci_builder=build.builder.builder,
        build_id=build.id,
        gitiles_host=context.gitiles_host,
        gitiles_project=context.gitiles_project,
        gitiles_ref=context.gitiles_ref,
        last_passed_gitiles_id=last_passed_gitiles_id,
        last_passed_commit_position=last_passed_commit_position,
        first_failed_gitiles_id=context.gitiles_id,
        first_failed_commit_position=first_failed_commit_position,
        rerun_builder_id=rerun_builder_id,
        test_failure_keys=test_failure_keys)
    analysis.Save()
    return analysis

  def SaveRerunBuildResults(self, rerun_build_entity, status,
                            detailed_test_failures):
    """Saves the results of the rerun build.

    Args:
      status (int): status of the build. See common_pb2 for available values.
      detailed_test_failures (dict): Test failures in the rerun build.
      Format is like:
      {
        'step_name': {
          'failures': {
            frozenset(['test1']): {
              'first_failed_build': {
                'id': 8765432109,
                'number': 123,
                'commit_id': 654321
              },
              'last_passed_build': None,
              'properties': {
                # Arbitrary information about the failure if exists.
              }
            },
          'first_failed_build': {
            'id': 8765432109,
            'number': 123,
            'commit_id': 654321
          },
          'last_passed_build': None,
          'properties': {
            # Arbitrary information about the failure if exists.
          }
        },
      }
    """
    rerun_build_entity.status = status
    rerun_build_entity.failures = []
    for step_ui_name, step_info in detailed_test_failures.iteritems():
      step_info['failures'] = step_info['failures'] or {frozenset([]): {}}
      for test_set in step_info['failures']:
        failure_entity = TestFailureInRerunBuild(
          step_ui_name=step_ui_name,
          test=next(iter(test_set)) if test_set else None)
        rerun_build_entity.failures.append(failure_entity)
    rerun_build_entity.put()
