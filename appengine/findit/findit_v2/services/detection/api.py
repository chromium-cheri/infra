# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging

from findit_v2.services import projects
from findit_v2.services.failure_type import StepFailureTypeEnum


def OnBuildFailure(context, build):
  """Processes the failed build within the given context.

  Args:
    context (findit_v2.services.context.Context): Scope of the analysis.
    bulid (buildbucket build.proto): ALL info about the build.
  """
  logging.info('Context of analysis: %r', context)
  logging.info('Failed build is: %r', build.id)

  failed_steps = []
  step_classifier_func = projects.GERRIT_PROJECTS[
      context.luci_project_name]['step-classifier-func']
  for step in build.steps:
    if step.status != 'FAILURE':
      continue
    failure_type = step_classifier_func(step)
    failed_steps.append((step, failure_type))

  is_compile_failure = any(
      fs[1] == StepFailureTypeEnum.COMPILE for fs in failed_steps)
  if is_compile_failure:
    _AnalyzeCompileFailure(context, build, failed_steps)

  logging.info('Unsupported failure types: %r', [fs[1] for fs in failed_steps])


def _AnalyzeCompileFailure(context, build, failed_steps):
  """Analyzes the compile failure."""
  # TODO(chanli): hook up regression detection and analysis.
  #pylint: disable=unused-argument
  raise NotImplementedError
