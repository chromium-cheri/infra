# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine.post_process import (
    DropExpectation,
    StepCommandContains,
    StatusSuccess,
)
from recipe_engine.recipe_api import Property

DEPS = [
    'codesearch',
    'recipe_engine/path',
    'recipe_engine/properties',
    'recipe_engine/step',
]

PROPERTIES = {
    'encoding': Property(kind=str, default='PROTO'),
}

def RunSteps(api, encoding):
  api.codesearch.set_config('chromium', PROJECT='chromium')
  kzip1 = api.path.start_dir / 'path' / 'to' / 'foo.kzip'
  kzip2 = api.path.start_dir / 'path' / 'to' / 'bar.kzip'
  kzip3 = api.path.start_dir / 'path' / 'to' / 'baz.kzip'
  combined_kzip_path = api.codesearch.run_kzip_merge(encoding, kzip1, kzip2, kzip3)
  assert combined_kzip_path


def GenTests(api):
  yield api.test(
      'default_encoding',
      api.post_process(
          StepCommandContains,
          'merge kzips',
          [
              '[START_DIR]/packages/kythe/tools/kzip',
              'merge',
              '--encoding',
              'PROTO',
              '--output',
              '[CLEANUP]/tmp_tmp_1',
              '[START_DIR]/path/to/foo.kzip',
              '[START_DIR]/path/to/bar.kzip',
              '[START_DIR]/path/to/baz.kzip',
          ],
      ),
      api.post_process(StatusSuccess),
      api.post_process(DropExpectation),
  )

  yield api.test(
      'alternate_encoding',
      api.properties(encoding='JSON'),
      api.post_process(
          StepCommandContains,
          'merge kzips',
          [
              '[START_DIR]/packages/kythe/tools/kzip',
              'merge',
              '--encoding',
              'JSON',
              '--output',
              '[CLEANUP]/tmp_tmp_1',
              '[START_DIR]/path/to/foo.kzip',
              '[START_DIR]/path/to/bar.kzip',
              '[START_DIR]/path/to/baz.kzip',
          ],
      ),
      api.post_process(StatusSuccess),
      api.post_process(DropExpectation),
  )
