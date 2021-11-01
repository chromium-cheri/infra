# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

COPYPE = 'Copy-PE.ps1'
ADDFILE = 'Copy-Item'

from . import add_windows_package


class Customization(object):
  """ Base customization class. Provides support for pinning and executing
      recipes.
  """

  def __init__(self, arch, scripts, configs, step, path, powershell, m_file,
               cipd, git, gcs):
    """ __init__ copies common module objects to class references. These are
        commonly used for all customizations"""
    self._arch = arch
    self._scripts = scripts
    self._step = step
    self._path = path
    self._powershell = powershell
    self._cipd = cipd
    self._git = git
    self._gcs = gcs
    self._file = m_file
    self._key = ''
    self._configs = configs

  def set_key(self, key):
    """ set_key is used to set the identification keys for the customization"""
    self._key = key

  def record_package(self, src):
    """ record_package records the given source for download"""
    if src:
      self._cipd.record_package(src)
      self._gcs.record_package(src)
      self._git.record_package(src)

  def get_local_src(self, src):
    """ get_local_src returns path on the bot to the referenced src"""
    if src.WhichOneof('src') == 'cipd_src':
      return self._cipd.get_local_src(src)
    if src.WhichOneof('src') == 'git_src':
      return self._git.get_local_src(src)
    if src.WhichOneof('src') == 'local_src':  # pragma: no cover
      return src.local_src
    if src.WhichOneof('src') == 'gcs_src':
      return self._gcs.get_local_src(src.gcs_src)
    return ''

  def add_windows_package(self, f, src):
    """ add_windows_package runs Add-WindowsPackage command in powershell.
        https://docs.microsoft.com/en-us/powershell/module/dism/add-windowspackage?view=windowsserver2019-ps
    """
    add_windows_package.install_package(self._powershell, f, src,
                                        self._workdir.join('mount'),
                                        self._scratchpad)

  def add_file(self, f):
    """ add_file runs Copy-Item in Powershell to copy the given file to image.
        https://docs.microsoft.com/en-us/powershell/module/microsoft.powershell.management/copy-item?view=powershell-5.1
    """
    src = self.get_local_src(f.src)
    if self._path.isdir(src):
      src.join('*')  # pragma: no cover
    self.execute_script('Add file {}'.format(src), ADDFILE, None, '-Path', src,
                        '-Recurse', '-Force', '-Destination',
                        self._workdir.join('mount', f.dst))

  def execute_script(self, name, command, logs=None, *args):
    """Executes the windows powershell script"""
    step_res = self._powershell(name, command, logs=logs, args=list(args))
    return step_res
