# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


PYTHON_VERSION_COMPATIBILITY = "PY2+3"


DEPS = [
     'recipe_engine/buildbucket',
  ]

def RunSteps(api):
    """Schedules the infra and infra_internal builds to test infra_superproject changes."""
    req = api.buildbucket.schedule_request(
        'infra-try-bionic-64',
        project='infra',
        bucket = 'try',
    )

    build = api.buildbucket.run(
        [req], raise_if_unsuccessful=True, step_name='schedule builds')[0]
