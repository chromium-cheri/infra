# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from PB.recipes.infra.windows_image_builder import windows_image_builder as wib
from PB.recipes.infra.windows_image_builder import (windows_image_common as
                                                    common)


def conv_to_win_path(path):
  """ Converts unix paths to windows ones."""
  return '\\'.join(path.split('/'))


def get_src_from_action(action):
  """ get_src_from_action returns src ref in action if any"""
  if action.WhichOneof('action') == 'add_file':
    return action.add_file.src
  if action.WhichOneof('action') == 'add_windows_package':
    return action.add_windows_package.src


def get_build_offline_customization(oc):
  acts = [get_build_actions(act) for act in oc.actions]
  return common.OfflineAction(actions=acts)


def ensure_dirs(m_file, dirs):
  """ ensure_dirs ensures that the correct dirs are created on the bot"""
  for d in dirs:
    m_file.ensure_directory('Ensure {}'.format(d), d)


def get_build_actions(action):
  if action.WhichOneof('action') == 'add_file':
    return common.Action(
        add_file=common.AddFile(
            src=action.add_file.src,
            dst=action.add_file.dst,
        ))
  if action.WhichOneof('action') == 'add_windows_package':
    return common.Action(
        add_windows_package=common.AddWindowsPackage(
            src=action.add_windows_package.src,
            args=action.add_windows_package.args,
        ))
  if action.WhichOneof('action') == 'edit_offline_registry':
    eor = common.EditOfflineRegistry()
    eor.CopyFrom(action.edit_offline_registry)
    eor.name = ''
    return common.Action(edit_offline_registry=eor)
