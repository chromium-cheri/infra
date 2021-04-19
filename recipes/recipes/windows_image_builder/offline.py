# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import os
import subprocess

from recipe_engine import post_process
from PB.recipes.infra.windows_image_builder import input as input_pb

DEPS = [
    'recipe_engine/platform',
    'recipe_engine/properties',
    'recipe_engine/step',
]

PROPERTIES = input_pb.Inputs

# TODO(actodd): Migrate all Windows ADK related functions to an api module
WIN_ADK_DIR = ('C:\Program Files (x86)\Windows Kits\\10'
               '\Assessment and Deployment Kit')
WIN_ADK_WINPE_DIR = WIN_ADK_DIR + '\Windows Preinstallation Environment'


def AssertWinAdkPresent(path=WIN_ADK_DIR):
  """Checks for the existence of the Windows ADK."""
  if os.path.isdir(path):
    print("Windows ADK present: ", path)
  else:
    assert False, "Failed to find Windows ADK: %s" % path


def AssertWinAdkWinpePresent(path=WIN_ADK_WINPE_DIR):
  """Checks for the existence of the Windows ADK Winpe Add-on."""
  if os.path.isdir(path):
    print("Windows ADK Winpe add-on present: ", path)
  else:
    assert False, "Failed to find Windows ADK Winpe add-on: %s" % path


# TODO(actodd): change all static values to parameters on this function
def InstallWinAdk():
  """Downloads the Windows ADK from CIPD and installs it."""
  # TODO(actodd): Switch to ensure file so that we can use refs
  # instead of version.
  # Ensure CIPD package present
  setup_tool = api.cipd.ensure_tool(
      package='infra/3pp/tools/win_adk/windows-amd64',
      version='2@10.1.19041.1',
      # TODO(actodd): reconfigure 3pp builder to preserve the software name
      executable_path='raw_source_0.exe')

  if not os.path.isfile(setup_tool):
    assert False, 'Failed to find Windows ADK Setup tool'
  cmd = [setup_tool, '/quiet', '/features +', '/ceip off']
  subprocess.call(cmd)
  #TODO(actodd): Determine what a good and bad return code would be


# TODO(actodd): change all static values to parameters on this function
def InstallWinAdkWinpe():
  """Downloads the Windows ADK Winpe Add-on from CIPD and installs it."""
  # TODO(actodd): Switch to ensure file so that we can use refs
  # instead of version.
  # Ensure CIPD package present
  setup_tool = api.cipd.ensure_tool(
      package='infra/3pp/tools/win_adk_winpe/windows-amd64',
      version='2@10.1.19041.1',
      # TODO(actodd): reconfigure 3pp builder to preserve the software name
      executable_path='raw_source_0.exe')

  if not os.path.isfile(setup_tool):
    assert False, 'Failed to find Windows ADK Winpe add-on Setup tool'
  cmd = [setup_tool, '/quiet', '/features +', '/ceip off']
  subprocess.call(cmd)
  #TODO(actodd): Determine what a good and bad return code would be


def EnsureWinAdkPresent():
  """Ensure the presence of the Windows ADK."""
  try:
    AssertWinAdkPresent()
  except AssertionError:
    InstallWinAdk()


def EnsureWinAdkWinpePresent():
  """Ensure the presence of the Windows ADK Winpe Add-on."""
  try:
    AssertWinAdkWinpePresent()
  except AssertionError:
    InstallWinAdkWinpe()


def RunSteps(api, inputs):
  """This recipe runs windows offline builder for a given user config."""
  if not api.platform.is_win:
      raise AssertionError("This recipe only runs on Windows")

  if not inputs.config_path:
      raise api.step.StepFailure("`config_path` is a required property")

  #TODO(actodd): Switch to api calls after implemented
  EnsureWinAdkPresent()
  EnsureWinAdkWinpePresent()

  with api.step.nest('read user config') as r:
      r.logs['read user config'] = 'succeed'


def GenTests(api):

  yield api.test('basic', api.platform('win', 64)) + api.properties(
      input_pb.Inputs(
          config_path="test_config"))

  yield (
      api.test('not_run_on_windows', api.platform('linux', 64)) +
      api.properties(
          input_pb.Inputs(
              config_path="test_config",
          ),
      ) +
      api.expect_exception('AssertionError'))

  yield (
      api.test('run_without_config_path', api.platform('win', 64)) +
      api.properties(
          input_pb.Inputs(
              config_path="",
          ),
      ) +
      api.post_process(post_process.StatusFailure))
