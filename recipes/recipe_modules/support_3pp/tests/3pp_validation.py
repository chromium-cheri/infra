# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine.config import List
from recipe_engine.recipe_api import Property

DEPS = [
    'recipe_engine/file',
    'recipe_engine/path',
    'recipe_engine/properties',
    'recipe_engine/step',
    'support_3pp',
]

PROPERTIES = {
    'test_name': Property(default=None, kind=str),
}


def RunSteps(api, test_name):
  builder = api.path['cache'].join('builder')
  api.support_3pp.validate_specs([builder.join('3pp', test_name, '3pp.pb')])


def GenTests(api):

  def test(test_name, spec_file_contents):
    return (api.test(test_name) + api.properties(test_name=test_name) +
            api.step_data('Validate 3pp specs.read %r' % test_name,
                          api.file.read_text(spec_file_contents)))

  yield (test(
      'missing_cpe', """
              create {
                source {
                  url {
                    download_url: "https://example.com/src.tar.gz"
                    version: "1.0"
                    extension: ".tar.gz"
                  }
                  unpack_archive: true
                }
              }""") + api.expect_exception('MissingCpeBaseAddress'))

  yield (test('empty_spec', '') + api.expect_exception('MissingOrEmptySpec'))

  yield (test('bad_parse', 'abcdefg') + api.expect_exception('BadParse'))

  # Specifically test our test API helper for the success case.
  yield (api.test('success') + api.properties(test_name='success') +
         api.support_3pp.example_valid_spec('success'))
