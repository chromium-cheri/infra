# Copyright 2022 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Wraps and executes cros_sdk commands."""

import logging

from chromite.lib import cros_build_lib

from .constants import PRINT_DEPS_SCRIPT_PATH
from .constants import PACKAGES_FAILING_TESTS
from .path_handler import PathHandler
from .setup import Setup


class CrosSdk:
  """Handles requests to cros_sdk."""

  def _Exec(self,
            cmd: list[str] | str,
            *,
            capture_output: bool = False,
            with_sudo: bool = False) -> cros_build_lib.CompletedProcess:
    """
    Execute |cmd| inside chroot.

    If |cmd| is strings, wraps it with shell.

    Args:
      cmd: command to execute. List of string arguments or string.
      capture_output: whether to capture command's output.
      with_sudo: whether to execute |cmd| with sudo.

    Returns:
      Execution result.
    """
    shell = isinstance(cmd, str)

    encoding = 'utf-8' if capture_output else None

    logging.debug("Executing: '%s'", cmd)
    run_func = cros_build_lib.sudo_run if with_sudo else cros_build_lib.run
    res = run_func(
        cmd,
        enter_chroot=True,
        shell=shell,
        capture_output=capture_output,
        encoding=encoding,
        check=True,
        print_cmd=False,
        chroot_args=['--chroot', self.setup.chroot_dir])
    return res

  def __init__(self, setup: Setup):
    self.setup = setup

  def StartWorkonPackages(self, package_names: list[str]) -> None:
    """
    Run cros_workon start with given packages.

    Args:
      package_names: list of packages names to work on.

    Raises:
      * cros_build_lib.CompletedProcess if command failed.
    """
    cmd = ['cros_workon', f"--board={self.setup.board}", "start"
          ] + package_names
    self._Exec(cmd)

  def StopWorkonPackages(self, package_names: list[str]) -> None:
    """
    Run cros_workon stop with given packages.

    Args:
      package_names: list of packages names to stop work on.

    Raises:
      * cros_build_lib.CompletedProcess if command failed.
    """
    cmd = ['cros_workon', f"--board={self.setup.board}", "stop"] + package_names
    self._Exec(cmd)

  def StartWorkonPackagesSafe(self, package_names: list[str]):
    """
    Safe version of start/stop workon. Preserve state of already workon
    packages.

    Args:
      package_names: list of packages names to work on.

    Returns:
      Handler to stop workon with 'with' statement.

    Raises:
      * cros_build_lib.CompletedProcess if command failed.
    """
    check_workon_cmd = ['cros_workon', f"--board={self.setup.board}", "list"]

    output = self._Exec(check_workon_cmd, capture_output=True).stdout
    workon_packages = set(output.split('\n'))
    non_workon_packages = [p for p in package_names if not p in workon_packages]

    logging.debug('Packages to start workon: %s', non_workon_packages)
    logging.debug('Packages already workon: %s',
                  [p for p in package_names if p in workon_packages])

    class WorkonRaii:

      def __init__(self, cros_sdk: CrosSdk, packages_to_workon: list[str]):
        self.cros_sdk = cros_sdk
        self.packages_to_workon = packages_to_workon

      def __enter__(self) -> 'WorkonRaii':
        if self.packages_to_workon and len(self.packages_to_workon) != 0:
          self.cros_sdk.StartWorkonPackages(self.packages_to_workon)
        return self

      def __exit__(self, type, value, traceback) -> None:
        if self.packages_to_workon and len(self.packages_to_workon) != 0:
          self.cros_sdk.StopWorkonPackages(self.packages_to_workon)

    return WorkonRaii(self, non_workon_packages)

  def BuildPackages(self, package_names: list[str]) -> None:
    """
    Build given packages and preserve build artifcats.

    Args:
      package_names: list of packages names to build.

    Raises:
      * cros_build_lib.CompletedProcess if command failed.
    """
    cmd = [
        'FEATURES="noclean"',
        'parallel_emerge',
        '--board',
        self.setup.board,
    ] + package_names

    cmd = ' '.join(cmd)
    self._Exec(cmd, with_sudo=True)

  def RunTests(self) -> None:
    """
    Builds available testable packages, runs tests and preserves build
    artifacts.

    Raises:
      * cros_build_lib.CompletedProcess if command failed.
    """
    skip_packages = list(PACKAGES_FAILING_TESTS) + self.setup.skip_packages
    cmd = [
        'FEATURES="noclean"', 'cros_run_unit_tests', '--board',
        self.setup.board, '--filter-only-cros-workon',
        '--no-testable-packages-ok', '--skip-packages',
        f'"{" ".join(skip_packages)}"'
    ]

    cmd = ' '.join(cmd)
    self._Exec(cmd)

  def GenerateCompileCommands(self, chroot_build_dir: str) -> str:
    """
    Call ninja and return compile commands as a string.

    Args:
      chroot_build_dir: package's build dir inside chroot.

    Returns:
      String with json compile commands.

    Raises:
      cros_build_lib.CompletedProcess if command failed.
    """
    ninja_cmd = ['ninja', '-C', chroot_build_dir, '-t', 'compdb', 'cc', 'cxx']

    return self._Exec(ninja_cmd, capture_output=True).stdout

  def GenerateGnTargets(self, chroot_root_dir: str,
                        chroot_build_dir: str) -> str:
    """
    Call gn desc and return gn targets as a string.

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
        'gn',
        'desc',
        f"--root={chroot_root_dir}",
        chroot_build_dir,
        '*',
        '--format=json',
    ]

    return self._Exec(gn_desc_cmd, capture_output=True).stdout

  def GenerateDependencyTree(self, package_names: list[str]) -> str:
    """
    Generate dependency tree for given packages.

    Return a dictionary with dependencies (see script/print_deps.py for
    detailed format).

    Utilizes chromite.lib.depgraph to fetch dependency tree. Depgraph has to be
    called from inside chroot so it lives in separate script file which is
    called via cros_sdk wrapper.

    Returns:
      String with json formatted dependencies dictionary.

    Raises:
      cros_build_lib.CompletedProcess if command failed.
    """
    use_flags = ''
    if self.setup.with_tests and not self.setup.with_build:
      # Add the test use flag if packages were built with tests. Do not add if
      # packages are not built yet.
      use_flags = 'USE="test"'
    cmd = [
        use_flags,
        PathHandler(self.setup).ToChroot(PRINT_DEPS_SCRIPT_PATH),
        self.setup.board
    ] + package_names
    cmd = ' '.join(cmd)
    return self._Exec(cmd, capture_output=True, with_sudo=True).stdout
