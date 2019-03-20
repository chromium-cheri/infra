# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine import recipe_test_api


class TarballsApiTestApi(recipe_test_api.RecipeTestApi):
  def available_versions(self, versions):
    """Mocks output of 'gsutil ls' to indicate all tarballs for given versions
    have been uploaded already.
    """
    files = []
    for v in versions:
      files.extend([
          'gs://chromium-browser-official/chromium-%s.tar.xz' % v,
          'gs://chromium-browser-official/chromium-%s-lite.tar.xz' % v,
          'gs://chromium-browser-official/chromium-%s-testdata.tar.xz' % v,
          'gs://chromium-browser-official/chromium-%s-nacl.tar.xz' % v,
      ])
    return self.override_step_data(
        'gsutil ls', stdout=self.m.raw_io.output('\n'.join(files)))
