# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine import recipe_api


class TarballsApi(recipe_api.RecipeApi):
  """API for querying artifacts produced by publish_tarball recipe."""

  # Google Storage bucket with all published tarballs.
  GS_BUCKET = 'chromium-browser-official'

  def __init__(self, **kwargs):
    super(TarballsApi, self).__init__(**kwargs)
    self._ls_result_cached = None

  @property
  def _ls_result(self):
    if self._ls_result_cached is None:
      self._ls_result_cached = self.m.gsutil(
          ['ls', 'gs://%s/' % self.GS_BUCKET],
          stdout=self.m.raw_io.output()).stdout
    return self._ls_result_cached

  @staticmethod
  def full_tarball(version):
    return 'chromium-%s.tar.xz' % version

  @staticmethod
  def lite_tarball(version):
    return 'chromium-%s-lite.tar.xz' % version

  @staticmethod
  def test_tarball(version):
    return 'chromium-%s-testdata.tar.xz' % version

  @staticmethod
  def nacl_tarball(version):
    return 'chromium-%s-nacl.tar.xz' % version

  def published_all_tarballs(self, version):
    return (self.published_full_tarball(version) and
            self.published_lite_tarball(version) and
            self.published_test_tarball(version) and
            self.published_nacl_tarball(version))

  def published_full_tarball(self, version):
    return self.full_tarball(version) in self._ls_result

  def published_lite_tarball(self, version):
    return self.lite_tarball(version) in self._ls_result

  def published_test_tarball(self, version):
    return self.test_tarball(version) in self._ls_result

  def published_nacl_tarball(self, version):
    return self.nacl_tarball(version) in self._ls_result
