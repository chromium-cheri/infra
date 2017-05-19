# Copyright 2017 The LUCI Authors. All rights reserved.
# Use of this source code is governed under the Apache License, Version 2.0
# that can be found in the LICENSE file.

from recipe_engine import recipe_api


class PackageRelocatorApi(recipe_api.RecipeApi):
  """Provides functionality to make a package relocatable."""

  def process(self, base, executable, step_name=None):
    """Modifies files in a package, rooted at "base", to be relocatable relative
    to the package's "executable".
    """
    step_name = step_name or 'make relocatable'
    if self.m.platform.is_mac:
      self.m.python(
          step_name,
          self.resource('mac_relocator.py'),
          [
              '--base', base,
              '--exe', executable,
          ],
      )
