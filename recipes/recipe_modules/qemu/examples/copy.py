# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine import post_process
from recipe_engine.post_process import DropExpectation, StatusSuccess
from recipe_engine.recipe_api import Property
DEPS = ['qemu', 'recipe_engine/path']

PYTHON_VERSION_COMPATIBILITY = 'PY3'


def RunSteps(api):
  # Test all the combinations of file copy
  api.path.mock_add_paths('[CACHE]/SrcDir', 'DIRECTORY')
  api.path.mock_add_paths('[CACHE]/SrcFile', 'File')
  api.path.mock_add_paths('[CACHE]/DestDir', 'DIRECTORY')
  api.path.mock_add_paths('[CACHE]/DestFile', 'File')
  api.qemu.copy(api.path['cache'].join('SrcDir'),
                api.path['cache'].join('DestDir'))
  api.qemu.copy(api.path['cache'].join('SrcDir'),
                api.path['cache'].join('DestFile'))
  api.qemu.copy(api.path['cache'].join('SrcFile'),
                api.path['cache'].join('DestDir'))
  api.qemu.copy(api.path['cache'].join('SrcFile'),
                api.path['cache'].join('DestFile'))


def GenTests(api):
  yield (api.test('test copy') + api.post_process(post_process.StatusSuccess) +
         api.post_process(post_process.DropExpectation))
