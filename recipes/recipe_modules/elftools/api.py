# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""This module offers tools and methods to modify ELF files."""

from recipe_engine import recipe_api


class ElfToolsApi(recipe_api.RecpieApi):

  def __init__(self, *args, **kwargs):
    super(self, ElfToolsApi).__init__(*args, **kwargs)
    self._patchelf_path = None

  def _ensure_patchelf(self):
    if not self._patchelf_path:
      base = self.m.path['start_dir'].join('elftools')
      self.m.cipd.ensure(base, {
          'infra/third_party/tools/patchelf/${platform}': 'version:0.9',
      })
      self._patchelf_path = base.join('patchelf')
    return self._patchelf_path

  def 
