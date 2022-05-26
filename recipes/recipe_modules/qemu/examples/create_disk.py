# Copyright 2022 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine.post_process import DropExpectation, StatusSuccess
from recipe_engine.recipe_api import Property

DEPS = ['qemu', 'recipe_engine/path']

PYTHON_VERSION_COMPATIBILITY = 'PY3'


def RunSteps(api):
  api.qemu.init('latest')
  # test good cases for both create_empty_disk and create_disk
  api.qemu.create_empty_disk('fat_disk', 'fat', 2048)
  # mock existence of cache directory
  api.path.mock_add_paths(api.path['cache'], 'DIRECTORY')
  # mock cleanup to be a file
  api.path.mock_add_paths(api.path['cleanup'], 'FILE')
  api.qemu.create_disk('ext4_disk', 'ext4', 2048,
                       [api.path['cache'], api.path['cleanup']])


def GenTests(api):
  yield (api.test('Test qemu init') + api.post_process(StatusSuccess) +
         api.post_process(DropExpectation))
