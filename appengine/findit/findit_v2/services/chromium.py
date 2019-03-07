# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from findit_v2.services.failure_type import StepFailureTypeEnum


def ClassifyStepFailureType(step):
  """ Returns the failure type of the given build step.

  Args:
    step (buildbucket step.proto): ALL info about the build step.
  """
  if step.name == 'compile':
    return StepFailureTypeEnum.COMPILE

  for log in step.logs:
    if log.name == 'step_metadata':
      return StepFailureTypeEnum.TEST

  return StepFailureTypeEnum.INFRA
