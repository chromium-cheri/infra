# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from PB.recipes.infra.windows_image_builder import windows_image_builder as wib
from . import helper


class CIPDDownloader:

  def __init__(self, step, cipd, cache):
    self._cipd = cipd
    self._step = step
    self._cache = cache
    self._ensure_file = self._cipd.EnsureFile()
    self._packages = {}

  def pin_packages(self, name, config):
    """ Pin the cipd packages to unique refs. This will make the src
        unique and allow for deterministic builds."""
    with self._step.nest(name):
      helper.iter_src(config, self.pin_src)

  def pin_src(self, src):
    if src.WhichOneof('src') == 'cipd_src':
      cipd_s = src.cipd_src
      cipd_s.refs = self._cipd.describe(
          '/'.join([cipd_s.package, cipd_s.platform]),
          cipd_s.refs).pin.instance_id

  def download_packages(self, name, config):
    """ download_packages collects all cipd refs from config and downloads the
        packages"""
    helper.iter_src(config, self.add_src_to_ensurefile)
    # Download all the packages collected
    self._cipd.ensure(self._cache, self._ensure_file, name=name)

  def add_src_to_ensurefile(self, src):
    """ add_src_to_ensurefile adds the given src to cipd ensurefile."""
    if src.WhichOneof('src') == 'cipd_src':
      cipd_s = src.cipd_src
      # Generate the location under _cache for downloading the package. The dir
      # structure includes refs to allow for using multiple instances of the
      # package
      loc = '/'.join([cipd_s.refs, cipd_s.package, cipd_s.platform])
      if loc not in self._packages:
        # Add src to packages dict. This avoids repeats of src downloads
        self._packages[loc] = cipd_s
        # Generate the complete package name
        pname = '/'.join([cipd_s.package, cipd_s.platform])
        # Add the package to the ensure file
        self._ensure_file.add_package(str(pname), str(cipd_s.refs), str(loc))

  def get_local_src(self, src):
    """Returns local path to given src and updated cipd_src"""
    key = '/'.join([src.refs, src.package, src.platform])
    # return the deref
    return self._cache.join(helper.conv_to_win_path(key))
