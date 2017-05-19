# Copyright 2017 The LUCI Authors. All rights reserved.
# Use of this source code is governed under the Apache License, Version 2.0
# that can be found in the LICENSE file.

from recipe_engine import recipe_api


class PackageRelocatorApi(recipe_api.RecipeApi):
  """Provides functionality to make a package relocatable."""

  def __init__(self, *args, **kwargs):
    super(PackageRelocatorApi, self).__init__(*args, **kwargs)
    self._patchelf_root = None


  def _ensure_patchelf(self):
    if not self._patchelf_root:
      with self.m.step.nest('install patchelf'):
        patchelf_root = self.m.path.mkdtemp('patchelf')
        self.m.cipd.ensure(patchelf_root, {
            'infra/third_party/tools/patchelf/${platform}': 'version:0.9',
        })
        self._patchelf_root = patchelf_root

    return self._patchelf_root

  def process(self, base, executable, lib_paths, step_name=None):
    """Modifies files in a package, rooted at "base", to be relocatable relative
    to the package's "executable".

    Args:
      lib_paths (list): List of library search paths underneath of "base".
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

    elif self.m.platform.is_linux:
      patchelf_root = self._ensure_patchelf()

      env = {
          'PATH': self.m.path.pathsep.join([str(patchelf_root), '%(PATH)s']),
      }
      with self.m.context(env=env):
        args = [
            '--base', base,
            '--exe', executable,
        ]
        for lib in lib_paths:
          args += ['--lib', lib]

        self.m.python(
            step_name,
            self.resource('linux_relocator.py'),
            args,
        )
