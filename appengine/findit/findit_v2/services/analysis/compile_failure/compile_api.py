# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging

from buildbucket_proto import common_pb2

from findit_v2.model.compile_failure import CompileFailureAnalysis
from findit_v2.model.compile_failure import CompileRerunBuild
from findit_v2.services import build_util
from findit_v2.services import projects
from findit_v2.services.analysis.compile_failure import compile_analysis_util
from findit_v2.services.failure_type import StepTypeEnum


def AnalyzeCompileFailure(context, build, compile_steps):  # pragma: no cover.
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


def _ProcessRerunBuildResult(context, rerun_build):
  """Gets results of a completed rerun build and save it in datastore.

  Args:
     context (findit_v2.services.context.Context): Scope of the analysis.
     rerun_build (buildbucket build.proto): ALL info about the rerun build.

   Returns:
     True if the rerun build entity is updated, otherwise False.
  """
  project_api = projects.GetProjectAPI(context.luci_project_name)
  assert project_api, 'Unsupported project %s.' % context.luci_project_name

  analyzed_build_id = build_util.GetAnalyzedBuildIdFromRerunBuild(rerun_build)
  if not analyzed_build_id:
    logging.error('analyzed_build_id not set in the rerun build %d.',
                  rerun_build.id)
    return False

  analysis = CompileFailureAnalysis.GetVersion(analyzed_build_id)
  if not analysis:
    logging.error('CompileFailureAnalysis missing for %d.', analyzed_build_id)
    return False

  rerun_build_entity = CompileRerunBuild.get_by_id(
      rerun_build.id, parent=analysis.key)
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


def OnCompileRerunBuildCompletion(context, rerun_build):
  """Processes the build and continues the analysis.

  Processes and stores results of the completed rerun build. And then resume the
  analysis to either start the next rerun build or identify the culprit.

  Args:
    context (findit_v2.services.context.Context): Scope of the analysis.
    rerun_build (buildbucket build.proto): ALL info about the rerun build.

  Returns:
    True if the rerun build entity is updated, otherwise False.
  """
  build_saved = _ProcessRerunBuildResult(context, rerun_build)
  if not build_saved:
    return False

  # TODO: Look for culprit based on rerun builds.
  # Trigger the next rerun build.
  return True
