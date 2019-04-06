# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Defines the chromium-specific APIs required by Findit."""

import logging

from findit_v2.services.failure_type import StepTypeEnum
from findit_v2.services.project_api import ProjectAPI


_COMPILE_STEP_NAME = 'build_packages'

class ChromeOSProjectAPI(ProjectAPI):

  def ClassifyStepType(self, step):
    """ Returns the failure type of the given build step.

    Args:
      step (buildbucket step.proto): ALL info about the build step.
    """
    if step.name == _COMPILE_STEP_NAME:
      return StepTypeEnum.COMPILE

    return StepTypeEnum.INFRA

  def GetCompileFailures(self, context, build, compile_steps):
    """Returns the detailed compile failures from a failed build.

    Args:
      context (findit_v2.services.context.Context): Scope of the analysis.
      build (buildbucket build.proto): ALL info about the build.
      compile_steps (buildbucket step.proto): The failed compile steps.

    Returns:
      (dict): Information about detailed compile failures.
      {
        'build_packages': {
          'pkg': {'rule': 'emerge', 'output_targets': ['pkg']},
          ...
        }

      }
    """
    # pylint: disable=unused-argument
    build_compile_failure_output = build.output.properties.get(
        'build_compile_failure_output')

    if not build_compile_failure_output:
      logging.debug('No build_compile_failure_output for ChromeOS build %d.',
                    build.id)
      return {
        _COMPILE_STEP_NAME: {}
    }

    failures_dict = {}
    for failure in build_compile_failure_output.get('failures', []):
      # Joins targets in a str for faster look up when looking for the same
      # failures in previous builds.
      targets_str = ' '.join(sorted(failure.get('output_targets', [])))
      failures_dict[targets_str] = failure

    return {
        _COMPILE_STEP_NAME: failures_dict
    }
