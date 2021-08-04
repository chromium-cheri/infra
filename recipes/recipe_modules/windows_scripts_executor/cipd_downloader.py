# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
from PB.recipes.infra.windows_image_builder import windows_image_builder as wib


class CIPDDownloader:

  def __init__(self, cipd, cache):
    self._cipd = cipd
    self._packages = {}
    self._cache = cache

  def download_packages(self, name, config):
    """ download_packages collects all cipd refs from config and downloads the
        packages"""
    self.update_package_list(config)
    ensure_file = self._cipd.EnsureFile()
    for _, pkg in self._packages.items():
      # Generate the complete package name
      pname = '/'.join([pkg.package, pkg.platform])
      # Generate the location under _cache for downloading the package. The dir
      # structure includes refs to allow for using multiple instances of the
      # package
      loc = '/'.join([pkg.refs, pkg.package, pkg.platform])
      # Add the package to the ensure file
      ensure_file.add_package(str(pname), str(pkg.refs), str(loc))
    # Download all the packages collected
    res = self._cipd.ensure(self._cache, ensure_file, name=name)
    for instance, val in res.items():
      # Update instance ID to the cipd refs
      self._packages[instance].refs = val[0].instance_id

  def update_package_list(self, config):
    """ get_package_list parses through the config and collects all the cipd
        packages and returns a dict containing all the packages"""
    # Collect all the cipd src in offline winpe customization
    wpec = config.offline_winpe_customization
    if wpec:
      for off_action in wpec.offline_customization:
        for action in off_action.actions:
          if action.WhichOneof('action') == 'add_file':
            if action.add_file.src.WhichOneof('src') == 'cipd_src':
              src = action.add_file.src.cipd_src
              # Keys are generated to be same as the dir under cache. CIPD uses
              # the same as keys in return info
              key = '/'.join([src.refs, src.package, src.platform])
              # Copy the package into the internal dict
              copy = wib.CIPDSrc()
              copy.CopyFrom(src)
              self._packages[key] = copy
    return self._packages

  def get_local_src(self, src):
    """Returns local path to given src and updated cipd_src"""
    key = '/'.join([src.refs, src.package, src.platform])
    # return the deref
    return self._cache.join(conv_to_win_path(key)), self._packages[key]


def conv_to_win_path(path):
  """ Converts unix paths to windows ones."""
  return '\\'.join(path.split('/'))
