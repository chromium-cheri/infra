# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Recipe to test LUCI CQ/CV itself."""

DEPS = [
  'recipe_engine/properties',
  'recipe_engine/step',
]


def RunSteps(api):
  step_res = api.step('Dummy step to set output properties', cmd=None)
  if api.properties.get('deny_full_run_reuse'):
    # TODO(tandrii): switch to api.cq once it gets rolled to infra/infra.
    step_res.presentation.properties['ok'] = True
    step_res.presentation.properties['$recipe_engine/cq/output'] = {'reuse': [
      {'mode_regexp': 'FULL_RUN', 'deny': True},
    ]}

def GenTests(api):
  yield api.test(
      'reuse OK',
      api.post_process(post_process.DropExpectation),
  )
  yield api.test(
      'reuse not full run',
      api.properties(deny_full_run_reuse=True),
      api.post_process(post_process.DropExpectation),
  )
