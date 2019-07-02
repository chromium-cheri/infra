# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Special logic of pre compile analysis.

Build with compile failures will be pre-processed to determine if a new compile
analysis is needed or not.
"""

from findit_v2.model import luci_build
from findit_v2.model.compile_failure import CompileFailure
from findit_v2.model.compile_failure import CompileFailureAnalysis
from findit_v2.model.compile_failure import CompileFailureGroup


def CreateFailure(failed_build_key, step_ui_name, first_failed_build_id,
                  last_passed_build_id, merged_failure_key, atomic_failure):
  """Creates a CompileFailure entity.

  Args:
    failed_build_key (LuciFailedBuild Key)
    step_ui_name (str): Name of the failed compile step.
    first_failed_build_id (int): Id of the build that such failure first time
      happened.
    last_passed_build_id (int): Id of the build that such target passed.
    merged_failure_key (CompileFailure Key): Key to the CompileFailure this
      failure entity should merge into.
    atomic_failure (frozenset): Set of the failed output targets.
  """
  return CompileFailure.Create(
      failed_build_key=failed_build_key,
      step_ui_name=step_ui_name,
      output_targets=list(atomic_failure or []),
      first_failed_build_id=first_failed_build_id,
      last_passed_build_id=last_passed_build_id,
      # Default to first_failed_build_id, will be updated later if matching
      # group exists.
      failure_group_build_id=first_failed_build_id,
      merged_failure_key=merged_failure_key)


def GetFailureEntitiesForABuild(build):
  build_entity = luci_build.LuciFailedBuild.get_by_id(build.id)
  assert build_entity, 'No LuciFailedBuild entity for build {}'.format(build.id)

  compile_failure_entities = CompileFailure.query(
      ancestor=build_entity.key).fetch()
  assert compile_failure_entities, (
      'No compile failure saved in datastore for build {}'.format(build.id))
  return compile_failure_entities


def CreateAndSaveFailureGroup(
    context, build, compile_failure_keys, last_passed_gitiles_id,
    last_passed_commit_position, first_failed_commit_position):
  group_entity = CompileFailureGroup.Create(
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
      compile_failure_keys=compile_failure_keys)
  group_entity.put()


def CreateAndSaveFailureAnalysis(
    luci_project, context, build, last_passed_gitiles_id,
    last_passed_commit_position, first_failed_commit_position, rerun_builder_id,
    compile_failure_keys):
  analysis = CompileFailureAnalysis.Create(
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
      compile_failure_keys=compile_failure_keys)
  analysis.Save()
  return analysis
