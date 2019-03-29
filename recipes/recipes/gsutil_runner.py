# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Tests to see how quickly we can download from Google Cloud Storage."""


DEPS = [
  'depot_tools/depot_tools',
  'depot_tools/gsutil',
  'recipe_engine/file',
  'recipe_engine/path',
  'recipe_engine/platform',
  'recipe_engine/properties',
  'recipe_engine/python',
  'recipe_engine/step',
  'recipe_engine/time',
]

def RunSteps(api):
  root_dir = api.path['tmp_base']
  git_dir_time = 0
  for i in range(10):
    start = time.time()
    api.gsutil.download('karenqian', '.git', root_dir, ['-m'])
    end = time.time()
    print(str(i), str(end-start))
    git_dir_time+= end-start
    api.python(
      'download_from_google_storage',
      api.depot_tools.download_from_google_storage_path,
      ['-m', 'karenqian', '-r', root_dir])
    print('TIME: ', str(git_dir_time/10))