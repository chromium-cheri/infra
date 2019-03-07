# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging


from v2.services import projects


def OnBuildFailure(context, build):
  """Processes the failed build within the given context.

  Args:
    context (v2.services.context.Context): Scope of the analysis.
    bulid (buildbucket build.proto): ALL info about the build.
  """
  logging.info('Context of analysis: %r', context)
  logging.info('Failed build is: %r', build.id)

  failed_steps = []
  step_classifier_func = projects.GERRIT_PROJECTS[context.luci_project_name]['step-classifier-func']
  for step in build.steps:
    if step.status != 'FAILURE':
      continue
    failure_type = step_classifier_func(step)
    failed_steps.append((step, failure_type))

  # TODO(chanli): hook up regression detection.
