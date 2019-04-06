# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging

from findit_v2.services.analysis.compile_failure import compile_util
from findit_v2.services.projects import GERRIT_PROJECTS


def AnalyzeCompileFailure(context, build, compile_steps):
  """Analyzes the compile failure.

  Args:
    context (findit_v2.services.context.Context): Scope of the analysis.
    build (buildbucket build.proto): ALL info about the build.
    compile_steps (buildbucket step.proto): The failed compile steps.
  """
  if context.luci_project_name == 'chromium':
    logging.info('Findit v2 has not supported chromium project yet.')
    return

  project_api = GERRIT_PROJECTS.get(context.luci_project_name)['project-api']
  assert project_api, 'Unsupported project {}'.format(context.luci_project_name)

  # Reads detailed compile failures and saves information in data store.
  detailed_compile_failures = project_api.GetCompileFailures(
    context, build, compile_steps)


  compile_util.SaveCompileFailures(context, build, detailed_compile_failures)

  # Looks for first failures and determines regression_ranges.

  # TODO(crbug.com/949836): Look for existing failure groups.




