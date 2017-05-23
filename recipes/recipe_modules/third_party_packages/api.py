# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine import recipe_api


class ThirdPartyPackagesApi(recipe_api.RecipeApi):
  """
  ThirdPartyPackagesApi provides support for building Infra third-party
  CIPD packages.
  """

  def patch_git_checkout(self, checkout, _tag):
    # NOTE: We currently ignore the tag and blindly apply this patch to all Git
    # checkouts. If it fails to apply, we need to regenerate the patch for the
    # new tag and choose based on tag.
    if self.m.platform.is_win:
      return

    patch = self.resource('git_2_13_0.posix.patch')
    with self.m.context(cwd=checkout):
      self.m.git('apply', patch)
