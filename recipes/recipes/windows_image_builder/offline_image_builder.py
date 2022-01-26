# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine import post_process

from PB.recipes.infra.windows_image_builder import input as input_pb
from PB.recipes.infra.windows_image_builder import windows_image_builder as wib

from RECIPE_MODULES.infra.windows_scripts_executor import test_helper as t

DEPS = [
    'recipe_engine/platform',
    'windows_adk',
    'windows_scripts_executor',
]

PYTHON_VERSION_COMPATIBILITY = 'PY3'

PROPERTIES = wib.Image


def RunSteps(api, image):
  """ This recipe executes offline_winpe_customization."""
  if not api.platform.is_win:
    raise AssertionError('This recipe can only run on windows')

  # this recipe will only execute the offline winpe customizations
  for cust in image.customizations:
    assert (cust.WhichOneof('cust') == 'offline_winpe_customization')

  # initialize the image to scripts executor
  api.windows_scripts_executor.init(image)

  # pinning all the refs and generating unique keys
  custs = api.windows_scripts_executor.process_customizations(image)

  # download all the required refs
  api.windows_scripts_executor.download_all_packages(image)

  # download and install the windows ADK and WinPE packages
  api.windows_sdk.ensure()

  # execute the customizations given
  api.windows_scripts_executor.execute_customizations(custs)


def GenTests(api):
  yield (api.test('not_run_on_windows', api.platform('linux', 64)) +
         api.expect_exception('AssertionError'))
