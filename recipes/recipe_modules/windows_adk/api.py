# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

DEPS = [
    'recipe_engine/cipd',
    'recipe_engine/context',
    'recipe_engine/step',
]

import os
import subprocess

from recipe_engine import recipe_api
from recipe_engine.recipe_api import Property

WIN_ADK_DIR = ('C:\Program Files (x86)\Windows Kits\\10'
  '\Assessment and Deployment Kit')
WIN_ADK_WINPE_DIR = WIN_ADK_DIR + '\Windows Preinstallation Environment'

class WindowsADKApi(recipe_api.RecipeApi):
  """API for using Windows ADK distributed via CIPD."""

  def __init__(
      self, win_adk_dir=WIN_ADK_DIR, win_adk_winpe_dir=WIN_ADK_WINPE_DIR,
      *args, **kwargs):
    super(WindowsADKApi, self).__init__(*args, **kwargs)

    self._win_adk_dir = win_adk_dir
    self._win_adk_winpe_dir = win_adk_winpe_dir


  def ensure_win_adk(self, path=self._win_adk_dir, install=True):
    """Ensure the presence of the Windows ADK."""
    if os.path.isdir(path):
      return # pragma: nocover

    with self.m.step.nest('ensure windows adk present'):
      with self.m.context(infra_steps=True):
        if install:
          self.install_win_adk()
        else:
          raise Exception("Windows ADK not present")


  def ensure_win_adk_winpe(self, path=self._win_adk_winpe_dir, install=True):
    """Ensure the presence of the Windows ADK Winpe Add-on."""
    if os.path.isdir(path):
      return # pragma: nocover

    with self.m.step.nest('ensure windows adk winpe add-on present'):
      with self.m.context(infra_steps=True):
        if install:
          self.install_win_adk_winpe()
        else:
          raise Exception("Windows ADK winpe add-on not present")


  # TODO(actodd): reconfigure 3pp builder to preserve the software name
  # TODO(actodd): Use ensure file for refs features
  def install_win_adk(
      self, package = 'infra/3pp/tools/win_adk/windows-amd64',
      version = '2@10.1.19041.1', executable_path = 'raw_source_0.exe'):
    """Downloads & Installs the Windows ADK."""

    setup_tool = api.cipd.ensure_tool(
      package = package, version = version,
      executable_path = executable_path)

    if not os.path.isfile(setup_tool):
      assert False, 'Failed to find Windows ADK Setup tool'
    cmd = [setup_tool, '/quiet', '/features +', '/ceip off']
    subprocess.call(cmd)
    self.ensure_win_adk(install=False)


  # TODO(actodd): reconfigure 3pp builder to preserve the software name
  # TODO(actodd): Use ensure file for refs features
  def install_win_adk_winpe(
      self, package = 'infra/3pp/tools/win_adk_winpe/windows-amd64',
      version = '2@10.1.19041.1', executable_path = 'raw_source_0.exe'):
    """Downloads & Installs the Windows ADK Winpe Add-on."""

    setup_tool = api.cipd.ensure_tool(
      package = package, version = version,
      executable_path = executable_path)

    if not os.path.isfile(setup_tool):
      assert False, 'Failed to find Windows ADK Winpe add-on Setup tool'
    cmd = [setup_tool, '/quiet', '/features +', '/ceip off']
    subprocess.call(cmd)
    self.ensure_win_adk_winpe(install=False)
