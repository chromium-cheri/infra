# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine import recipe_test_api

_EXAMPLE_VALID_SPEC = """
create {
  source {
    url {
      download_url: "https://example.com/src.tar.gz"
      version: "1.0"
      extension: ".tar.gz"
    }
    unpack_archive: true
    cpe_base_address: "any_value"
  }
}
"""


class Support3ppTestApi(recipe_test_api.RecipeTestApi):

  def example_valid_spec(self, pkg_name):
    return self.step_data('Validate 3pp specs.read %r' % pkg_name,
                          self.m.file.read_text(_EXAMPLE_VALID_SPEC))
