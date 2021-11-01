# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
from . import cipd_manager
from . import git_manager
from . import gcs_manager
from . import helper


class Source:

  def __init__(self, cache, step, path, m_file, raw_io, cipd, gsutil, gitiles,
               git):
    # dir to store CIPD downloaded packages
    cipd_dir = cache.join('CIPDPkgs')
    # dir to store GIT downloaded packages
    git_dir = cache.join('GITPkgs')
    # dir to store GCS downloaded packages
    gcs_dir = cache.join('GCSPkgs')
    helper.ensure_dirs(m_file, [
        cipd_dir, git_dir, gcs_dir,
        gcs_dir.join('chrome-gce-images', 'WIB-WIM')
    ])
    self._cipd = cipd_manager.CIPDManager(step, cipd, path, cipd_dir)
    self._gcs = gcs_manager.GCSManager(step, gsutil, path, m_file, raw_io,
                                       gcs_dir)
    self._git = git_manager.GITManager(step, gitiles, git, m_file, path,
                                       git_dir)

  def record_download(self, src):
    self._gcs.record_package(src)
    self._git.record_package(src)
    self._cipd.record_package(src)

  def pin(self):
    self._gcs.pin_packages()
    self._cipd.pin_packages()
    self._git.pin_packages()

  def download(self):
    self._gcs.download_packages()
    self._git.download_packages()
    self._cipd.download_packages()

  def record_upload(self, gcs_src, orig=''):
    self._gcs.record_upload(gcs_src, orig)

  def get_local_src(self, src):
    if src and src.WhichOneof('src') == 'gcs_src':
      return self._gcs.get_local_src(src)
    if src and src.WhichOneof('src') == 'git_src':
      return self._git.get_local_src(src)
    if src and src.WhichOneof('src') == 'cipd_src':
      return self._cipd.get_local_src(src)
    if src and src.WhichOneof('src') == 'local_src':
      return src.local_src  # pragma: no cover

  def get_url(self, src):
    return self._gcs.get_gs_url(src)

  def upload(self):
    self._gcs.upload_packages()
