# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""The core logic of compile analysis."""

from collections import defaultdict
import logging

from google.appengine.ext import ndb

from findit_v2.model.compile_failure import CompileFailure
from findit_v2.model.luci_build import LuciFailedBuild
from findit_v2.services.analysis import build_util
from findit_v2.services.failure_type import StepTypeEnum
from findit_v2.services.projects import GERRIT_PROJECTS


_MAX_BUILDS_TO_CHECK = 20


def SaveCompileFailures(context, build, detailed_compile_failures):
  """Saves the failed build and compile failures in data store.

  Args:
    context (findit_v2.services.context.Context): Scope of the analysis.
    build (buildbucket build.proto): ALL info about the build.
    detailed_compile_failures (dict): A dict of detailed compile failures.
      {
          compile_step_name: {
            'a.o pkg': {
              'output_targets': ['a.o', 'pkg'],
              'rule': 'rule',
              'dependencies': ['a.cc', ...],
              'files': {
                'a/b/c.cc': [307],
                'a/b/d.cc': [123],
              }
            }
          }
      }
  """
  build_entity = build_util.SaveFailedBuild(
    context, build, StepTypeEnum.COMPILE)
  assert build_entity, 'Failed to create failure entity for build {}'.format(
    build.id)

  failed_build_key = build_entity.key
  compile_failure_entities = []
  for step_ui_name, failures in detailed_compile_failures.iteritems():
    if not failures:
      # Cannot get detailed compile failure info, saves step level info only.
      new_entity = CompileFailure.Create(
        build_id=build.id,
        failed_build_key=failed_build_key,
        step_ui_name=step_ui_name,
        output_targets=None)
      compile_failure_entities.append(new_entity)
      continue

    for failure in failures:
      new_entity = CompileFailure.Create(
          build_id=build.id,
          failed_build_key=failed_build_key,
          step_ui_name=step_ui_name,
          output_targets=failure.get('output_targets'),
          rule=failure.get('rule'),
          dependencies=failure.get('dependencies'))
      compile_failure_entities.append(new_entity)

  ndb.put_multi(compile_failure_entities)


def GetCompileFailureInfoInPreviousBuildFromBuildbucket(
      build, detailed_compile_failures):
  """Gets compile failure info from previous build.

  Args:
    build (buildbucket build.proto): ALL info about the build.
  """
  previous_failures_info = defaultdict(dict)

  luci_project = build.builder.project
  luci_bucket = build.builder.bucket
  luci_builder = build.builder.builder
  current_build_number = build.number

  for p_build in build_util.IteratePreviousBuildsFrom(
      luci_project, luci_bucket, luci_builder, current_build_number,
      _MAX_BUILDS_TO_CHECK):
    if p_build.status == 'SUCCESS':
      return previous_failures_info

    for step_ui_name, failures in detailed_compile_failures.iteritems():





def UpdateCompileFailuresWithFirstFailureInfo(build, detailed_compile_failures):
  """Updates detailed_compile_failures with first failure info.

  For the failures also happened in the previous build, update their
  first_failed_build_id and failure_group_build_id with the values in the
  previous build.

  Reasons for failures not in the previous build:
  + Previous build didn't fail or doesn't have the same type of failures - more
    likely
  + Findit didn't process the previous build - less likely, but could happen
    when Findit just starts to support a builder.
  + Broken data.

  Returns:
    None, though detailed_compile_failures is updated if first failures are
      found.
  """
  previous_build_entity = build_util.GetPreviousFailedBuildEntity(build.id)

  if (previous_build_entity and
      previous_build_entity.build_failure_type != StepTypeEnum.COMPILE):
    # Previous build has other type of failures, so all failures in current
    # build are first failures.
    return detailed_compile_failures

  if not previous_build_entity:
    # Assumes Findit doesn't store the previous build because it passed.
    # It's actually also possible that the previous build also failed, but
    # Findit just started to support that builder.
    previous_failures_info = (
        GetCompileFailureInfoInPreviousBuildFromBuildbucket(
            build, detailed_compile_failures))
  else:
    previous_build_key = previous_build_entity.key
    previous_failures = CompileFailure.query(
        ancestor=previous_build_key).fetch()
    assert previous_failures, (
        'Failed to get compile failure entities for build {}'.format(
        previous_build_entity.build_id))

    previous_failures_info = defaultdict(dict)
    for p_failure in previous_failures:
      targets_str = ' '.join(sorted(p_failure.output_targets))
      previous_failures_info[p_failure.step_ui_name][targets_str] = {
        'output_targets': p_failure.output_targets,
        'first_failed_build_id': p_failure.first_failed_build_id,
        'failure_group_build_id': p_failure.failure_group_build_id
      }

  for step_ui_name, failures in detailed_compile_failures.iteritems():
    if not previous_failures_info.get(step_ui_name):
      # No failures in this step in previous build.
      continue

    previous_failures_in_step = previous_failures_info[step_ui_name]
    for targets_str, failure in failures.iteritems():
      if previous_failures_in_step.get(targets_str):
        failure['first_failed_build_id'] = previous_failures_in_step[
            targets_str]['first_failed_build_id']
        failure['failure_group_build_id'] = previous_failures_in_step[
            targets_str]['failure_group_build_id']


def DetectFirstFailures(context, build, detailed_compile_failures):
  """Check previous builds on the builder to look for first failures."""
  current_failures_in_previous_builds, all_failures_in_previous_builds = (
    GetFirstFailuresInCurrentBuild(
    build, detailed_compile_failures))

  # for step_ui_name, failures in detailed_compile_failures.iteritems():
  #   for



