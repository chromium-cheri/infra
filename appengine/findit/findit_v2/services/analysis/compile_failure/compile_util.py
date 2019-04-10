# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""The core logic of compile analysis."""

from buildbucket_proto import common_pb2
from google.appengine.ext import ndb
from google.protobuf.field_mask_pb2 import FieldMask

from common.waterfall import buildbucket_client
from findit_v2.model.compile_failure import CompileFailure
from findit_v2.services import projects
from findit_v2.services.analysis import build_util
from findit_v2.services.failure_type import StepTypeEnum

_MAX_BUILDS_TO_CHECK = 20


def SaveCompileFailures(context, build, detailed_compile_failures):
  """Saves the failed build and compile failures in data store.

  Args:
    context (findit_v2.services.context.Context): Scope of the analysis.
    build (buildbucket build.proto): ALL info about the build.
    detailed_compile_failures (dict): A dict of detailed compile failures.
      {
        'build_packages': {
          'failures': {
            'pkg': {
              'rule': 'emerge',
              'output_targets': ['pkg'],
              'first_failed_build_id': 8765432109,
              'last_pass_build_id': None
            },
            ...
          },
          'first_failed_build_id': 8765432109,
          'last_pass_build_id': None
        },

      }
  """
  build_entity = build_util.SaveFailedBuild(context, build,
                                            StepTypeEnum.COMPILE)
  assert build_entity, 'Failed to create failure entity for build {}'.format(
      build.id)

  failed_build_key = build_entity.key
  compile_failure_entities = []
  for step_ui_name in detailed_compile_failures:
    failures = detailed_compile_failures[step_ui_name]['failures']
    if not failures:
      # Cannot get detailed compile failure info, saves step level info only.
      new_entity = CompileFailure.Create(
          failed_build_key=failed_build_key,
          step_ui_name=step_ui_name,
          output_targets=None,
          first_failed_build_id=detailed_compile_failures[step_ui_name].get(
              'first_failed_build_id'),
          failure_group_build_id=detailed_compile_failures[step_ui_name].get(
              'failure_group_build_id'),
      )
      compile_failure_entities.append(new_entity)
      continue

    for failure in failures.itervalues():
      new_entity = CompileFailure.Create(
          failed_build_key=failed_build_key,
          step_ui_name=step_ui_name,
          output_targets=failure.get('output_targets'),
          first_failed_build_id=failure.get('first_failed_build_id'),
          failure_group_build_id=failure.get('failure_group_build_id'),
          rule=failure.get('rule'),
          dependencies=failure.get('dependencies'))
      compile_failure_entities.append(new_entity)

  ndb.put_multi(compile_failure_entities)


def _UpdateCompileFailuresWithPreviousBuildInfo(detailed_compile_failures,
                                                prev_build,
                                                prev_step_ui_name=None):
  """Batch updates the failures with the previous build's info."""
  for step_ui_name in detailed_compile_failures:
    if (prev_step_ui_name and
        prev_step_ui_name != step_ui_name):  # pragma: no cover
      continue

    # Updates step level last pass build id.
    detailed_compile_failures[step_ui_name][
        'last_pass_build_id'] = detailed_compile_failures[step_ui_name][
            'last_pass_build_id'] or prev_build.id

    # Updates target level last pass build id.
    failures = detailed_compile_failures[step_ui_name]['failures']
    for failure in failures.itervalues():
      failure[
          'last_pass_build_id'] = failure['last_pass_build_id'] or prev_build.id


def DetectFirstFailures(context, build, detailed_compile_failures):
  """Updates detailed_compile_failures with first failure info.

  Args:
    context (findit_v2.services.context.Context): Scope of the analysis.
    build (buildbucket build.proto): ALL info about the build.
    detailed_compile_failures (dict): A dict of detailed compile failures.
       {
        'build_packages': {
          'failures': {
            'pkg': {
              'rule': 'emerge',
              'output_targets': ['pkg'],
              'first_failed_build_id': 8765432109,
              'last_pass_build_id': None
            },
            ...
          },
          'first_failed_build_id': 8765432109,
          'last_pass_build_id': None
        },

      }
  """

  luci_project = context.luci_project_name

  project_api = projects.GERRIT_PROJECTS[luci_project]['project-api']
  assert project_api, 'Unsupported project {}'.format(luci_project)

  # Gets previous builds, the builds are sorted by build number in descending
  # order.
  # No steps info in each build considering the response size.
  # Requests to buildbucket for each failed build separately.
  previous_builds = build_util.GetPreviousBuilds(build, _MAX_BUILDS_TO_CHECK)

  need_go_back = False
  for prev_build in previous_builds:
    if prev_build.status == common_pb2.SUCCESS:
      # Found a passed build, update all failures.
      _UpdateCompileFailuresWithPreviousBuildInfo(detailed_compile_failures,
                                                  prev_build)
      return

    # Gets detailed information about the build and checks if compile
    # failures happened in it.
    detailed_prev_build = buildbucket_client.GetV2Build(
        prev_build.id, fields=FieldMask(paths=['*']))

    # Looks for compile steps in previous build. Here only the failed compile
    # steps in current build are relevant.
    prev_compile_steps = {
        s.name: s
        for s in detailed_prev_build.steps
        if s.name in detailed_compile_failures
    }
    # Looks for compile steps that failed in both current build and this build.
    prev_failed_compile_steps = {
        step_name: step
        for step_name, step in prev_compile_steps.iteritems()
        if step.status == common_pb2.FAILURE
    }
    prev_failures = project_api.GetCompileFailures(
        detailed_prev_build, prev_failed_compile_steps
        .values()) if prev_failed_compile_steps else {}

    for step_ui_name in detailed_compile_failures:
      if not prev_compile_steps.get(step_ui_name):
        # For some reason the compile step didn't run in the previous build.
        need_go_back = True
        continue

      if prev_compile_steps.get(step_ui_name) and prev_compile_steps[
          step_ui_name].status == common_pb2.SUCCESS:
        # The step passed in the previous build, update all failures in this
        # step.
        _UpdateCompileFailuresWithPreviousBuildInfo(
            detailed_compile_failures,
            detailed_prev_build,
            prev_step_ui_name=step_ui_name)
        continue

      if not prev_failed_compile_steps.get(step_ui_name):
        # The step didn't pass nor fail, Findit cannot get useful information
        # from it, going back.
        need_go_back = True
        continue

      step_last_pass_found = True
      failures = detailed_compile_failures[step_ui_name]['failures']
      for targets_str, failure in failures.iteritems():
        if failure['last_pass_build_id']:
          # Last pass has been found for this failure, skip the failure.
          continue

        if prev_failures[step_ui_name]['failures'].get(targets_str):
          # The same failure happened in the previous build, going back.
          failure['first_failed_build_id'] = detailed_prev_build.id
          detailed_compile_failures[step_ui_name][
              'first_failed_build_id'] = detailed_prev_build.id
          need_go_back = True
          step_last_pass_found = False
        else:
          # The failure didn't happen in the previous build, first failure found
          failure['last_pass_build_id'] = detailed_prev_build.id

      if step_last_pass_found:
        detailed_compile_failures[step_ui_name][
            'last_pass_build_id'] = detailed_prev_build.id

    if not need_go_back:
      return
