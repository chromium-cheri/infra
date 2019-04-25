# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging

from buildbucket_proto import common_pb2

from findit_v2.model.compile_failure import CompileRerunBuild
from findit_v2.services import build_util
from findit_v2.services import projects
from findit_v2.services.analysis.compile_failure import compile_analysis_util
from findit_v2.services.failure_type import StepTypeEnum


def AnalyzeCompileFailure(context, build, compile_steps):
  """Analyzes the compile failure.

  Args:
    context (findit_v2.services.context.Context): Scope of the analysis.
    build (buildbucket build.proto): ALL info about the build.
    compile_steps (buildbucket step.proto): The failed compile steps.
  """
  if context.luci_project_name in projects.LUCI_PROJECTS:  # pragma: no cover.
    logging.error('Findit v2 is not ready yet')
    return

  if context.luci_project_name == 'chromium':
    logging.warning('Findit does not support chromium project in v2.')
    return

  project_api = projects.GetProjectAPI(context.luci_project_name)
  assert project_api, 'Unsupported project {}'.format(context.luci_project_name)

  # Reads detailed compile failures and saves information in data store.
  detailed_compile_failures = project_api.GetCompileFailures(
      build, compile_steps)

  # Updates detailed_compile_failures for first failures.
  compile_analysis_util.DetectFirstFailures(context, build,
                                            detailed_compile_failures)
  # TODO(crbug.com/949836): Look for existing failure groups.
  compile_analysis_util.SaveCompileFailures(context, build,
                                            detailed_compile_failures)

  first_failures_in_current_build = (
      compile_analysis_util.GetFirstFailuresInCurrentBuild(
          context, build, detailed_compile_failures))

  if not first_failures_in_current_build['failures']:
    # No first time failures in current build. No need for a new analysis.
    return

  compile_analysis_util.SaveCompileAnalysis(context, build,
                                            first_failures_in_current_build)

  compile_analysis_util.TriggerRerunBuilds(context, build.id, build)


def ProcessRerunBuildResult(context, rerun_build):
  project_api = projects.GetProjectAPI(context.luci_project_name)
  assert project_api, 'Unsupported project {}'.format(context.luci_project_name)

  rerun_build_entity = CompileRerunBuild.get_by_id(rerun_build.id)
  if not rerun_build_entity:
    logging.error('CompileRerunBuild entity for build %d missing.',
                  rerun_build.id)
    return False

  detailed_compile_failures = {}
  if rerun_build.status == common_pb2.FAILURE:
    failed_steps = build_util.GetFailedStepsInBuild(context, rerun_build)
    compile_steps = [
        fs[0] for fs in failed_steps if fs[1] == StepTypeEnum.COMPILE
    ]
    detailed_compile_failures = project_api.GetCompileFailures(
        rerun_build, compile_steps) if compile_steps else {}

  rerun_build_entity.SaveRerunBuildResults(rerun_build.status,
                                           detailed_compile_failures)
  return True
