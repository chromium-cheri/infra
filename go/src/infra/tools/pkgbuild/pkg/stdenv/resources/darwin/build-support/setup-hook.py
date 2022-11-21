# Copyright 2022 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Setup script with linux specified hooks."""
# pylint: disable=global-at-module-level
# pylint: disable=undefined-variable

import pathlib


def setup(exe) -> None:
  """Build hooks for darwin."""

  def pre_unpack(exe) -> bool:
    base = pathlib.Path(exe.env['osx_developer_root'])
    exe.add_to_search_path(Execution.ENV_PATH, base.joinpath('usr', 'bin'))

    toolchain = base.joinpath('Toolchains', 'XcodeDefault.xctoolchain')
    exe.add_to_search_path(Execution.ENV_PATH, toolchain.joinpath('usr', 'bin'))
    #exe.add_to_search_path('LIBRARY_PATH', toolchain.joinpath('usr', 'lib'))
    #exe.add_to_search_path('CPATH', toolchain.joinpath('usr', 'include'))

    sdk = base.joinpath('Platforms', 'MacOSX.platform', 'Developer', 'SDKs',
                        'MacOSX.sdk')
    exe.add_to_search_path(Execution.ENV_PATH, sdk.joinpath('usr', 'bin'))
    #exe.add_to_search_path('LIBRARY_PATH', sdk.joinpath('usr', 'lib'))
    #exe.add_to_search_path('CPATH', sdk.joinpath('usr', 'include'))

    return True

  exe.add_hook('preUnpack', pre_unpack)

setup(exe)
