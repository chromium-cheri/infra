# Copyright 2022 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Wraps and executes cros_sdk commands."""

import logging
from typing import List, Union

from chromite.lib import cros_build_lib
from lib import constants
from lib import path_handler
from lib import setup as setup_module


class CrosSdk:
  """Handles requests to cros_sdk."""

  def _Exec(
      self,
      cmd: Union[List[str], str],
      *,
      capture_output: bool = False,
      with_sudo: bool = False,
  ) -> cros_build_lib.CompletedProcess:
    """Execute |cmd| inside chroot.

    If |cmd| is strings, wraps it with shell.

    Args:
      cmd: command to execute. List of string arguments or string.
      capture_output: whether to capture command's output.
      with_sudo: whether to execute |cmd| with sudo.

    Returns:
      Execution result.
    """

    shell = isinstance(cmd, str)

    encoding = "utf-8" if capture_output else None

    logging.debug("Executing: '%s'", cmd)
    run_func = (
        self.setup.chroot.sudo_run if with_sudo else self.setup.chroot.run)
    res = run_func(
        cmd,
        shell=shell,
        capture_output=capture_output,
        encoding=encoding,
        check=True,
        print_cmd=False,
    )
    return res

  def __init__(self, setup: setup_module.Setup):
    self.setup = setup

  def BuildPackages(self, package_names: List[str]) -> None:
    """Builds given packages and preserves build artifacts.

    Args:
      package_names: list of packages to build.

    Raises:
      * cros_build_lib.CompletedProcess if command failed.
    """
    features = ["noclean"]
    if self.setup.with_tests:
      features.append("test")
    cmd = " ".join([
        f'FEATURES="{" ".join(features)}"',
        "parallel_emerge",
        "--board",
        self.setup.board,
    ] + package_names)
    self._Exec(cmd, with_sudo=True)

  def GenerateCompileCommands(self, chroot_build_dir: str) -> str:
    """Call ninja and return compile commands as a string.

    Args:
      chroot_build_dir: package's build dir inside chroot.

    Returns:
      String with json compile commands.

    Raises:
      cros_build_lib.CompletedProcess if command failed.
    """
    ninja_cmd = [
        "ninja",
        "-C",
        chroot_build_dir,
        "-t",
        "compdb",
        "cc",
        "cxx",
    ]

    return self._Exec(ninja_cmd, capture_output=True).stdout

  def GenerateGnTargets(self, chroot_root_dir: str,
                        chroot_build_dir: str) -> str:
    """Call gn desc and return gn targets as a string.

    Args:
      chroot_root_dir: package's dir containing upper most .gn file inside
        chroot.
      chroot_build_dir: package's build dir inside chroot.

    Returns:
      String with json gn targets.

    Raises:
      cros_build_lib.CompletedProcess if command failed.
    """
    gn_desc_cmd = [
        "gn",
        "desc",
        f"--root={chroot_root_dir}",
        chroot_build_dir,
        "*",
        "--format=json",
    ]

    return self._Exec(gn_desc_cmd, capture_output=True).stdout

  def GenerateDependencyTree(self, package_names: List[str]) -> str:
    """Generate dependency tree for given packages.

    Return a dictionary with dependencies (see script/print_deps.py for
    detailed format).

    Utilizes chromite.lib.depgraph to fetch dependency tree. Depgraph has to be
    called from inside chroot so it lives in separate script file which is
    called via cros_sdk wrapper.

    Args:
      package_names: list of packages to search dependencies for.

    Returns:
      String with json formatted dependencies dictionary.

    Raises:
      cros_build_lib.CompletedProcess if command failed.
    """

    # TODO(asumaneev): Some packages need specific USE flag for emerge (e.g.
    # arc-base needs USE=arcpp or USE=arcvm). Without them emerge fails and
    # cros_sdk raises an exception.

    features = []
    if self.setup.with_tests:
      features.append("test")
    cmd = " ".join([
        f'FEATURES="{" ".join(features)}"',
        path_handler.PathHandler(self.setup).ToChroot(
            constants.PRINT_DEPS_SCRIPT_PATH),
        self.setup.board,
    ] + package_names)
    return self._Exec(cmd, capture_output=True, with_sudo=True).stdout
