# Copyright 2019 The LUCI Authors. All rights reserved.
# Use of this source code is governed under the Apache License, Version 2.0
# that can be found in the LICENSE file.

"""Launches multiple builds at the same revision."""

from recipe_engine.config import List
from recipe_engine.config import Single
from recipe_engine.recipe_api import Property


DEPS = [
    'recipe_engine/buildbucket',
    'recipe_engine/swarming',
]

def RunSteps(api):
  params = {
      'builder': 'infra-try-presubmit',
      'bucket': 'try',
      'project': 'infra',
    'swarming_parent_run_id': api.swarming.task_id,
  }

  api.buildbucket.run([api.buildbucket.schedule_request(**params)],
                      raise_if_unsuccessful=True)


def GenTests(api):
  yield api.test('basic')
