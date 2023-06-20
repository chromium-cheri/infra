# Copyright 2022 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Organizes the workflow according to input parameters."""

import logging
import os
from typing import List

from lib import build_dir
from lib import cdb
from lib import constants
from lib import cros_sdk
from lib import gn_targets
from lib import package as package_module
from lib import package_sleuth
from lib import setup as setup_module


def _GetSortedPackages(
    packages_list: List[package_module.Package],
) -> List[package_module.Package]:
  """Sort packages topologically.

  Packages graph is according to package dependencies: more independent
  packages go first.

  Args:
    packages_list: list of packages with their dependencies.

  Returns:
    List of sorted packages.
  """
  result_packages = []
  packages_dict = {p.full_name: p for p in packages_list}

  in_degrees = {p.full_name: 0 for p in packages_list}
  for p in packages_list:
    for dep in p.dependencies:
      in_degrees[dep.name] = in_degrees[dep.name] + 1

  queue = [p_name for p_name in in_degrees if in_degrees[p_name] == 0]
  while queue:
    p_name = queue.pop(0)
    result_packages.append(packages_dict[p_name])
    for dep in packages_dict[p_name].dependencies:
      in_degrees[dep.name] = in_degrees[dep.name] - 1
      if in_degrees[dep.name] == 0:
        queue.append(dep.name)
    assert len(result_packages) <= len(
        packages_list
    ), "Too many sorted packages. Probably because of circular dependencies"

  assert len(result_packages) == len(packages_list), "Missing some packages"

  result_packages.reverse()
  return result_packages


class Conductor:
  """Orchestrates whole process."""

  def __init__(self, setup: setup_module.Setup):
    self.setup = setup
    self.cros_sdk = cros_sdk.CrosSdk(self.setup)

  def Prepare(self,
              package_names: List[str],
              *,
              ignore_unsupported: bool = False) -> None:
    """Prepares packages to be processes.

      Does:
      * List packages:
        * If |package_names| - fetches given packages and their dependencies.
        * If not |package_names| - fetches all available packages.
      * If |ignore_unsupported|:
        * Ignore any packages marked as unsupported from processing as
          well as their dependencies.

    Args:
      package_names: list of full package names to prepare.
      ignore_unsupported: whether to filter unsupported packages before
        preparation.
    """

    assert os.path.isdir(
        self.setup.board_dir), f"Board is not set up: {self.setup.board}"

    sleuth = package_sleuth.PackageSleuth(self.setup)

    if ignore_unsupported:
      unsupported_packages = constants.TEMPORARY_UNSUPPORTED_PACKAGES
      if self.setup.with_build:
        unsupported_packages.update(
            constants.TEMPORARY_UNSUPPORTED_PACKAGES_WITH_BUILD)
      if self.setup.with_tests:
        unsupported_packages.update(
            constants.TEMPORARY_UNSUPPORTED_PACKAGES_WITH_TESTS)
      supported_packages = [
          pn for pn in package_names if pn not in unsupported_packages
      ]

      logging.warning(
          "Unsupported input packages: %s",
          (set(package_names).difference(supported_packages)),
      )
    else:
      supported_packages = package_names

    packages_list, ignored_packages_list = sleuth.ListPackages(
        packages_names=supported_packages)

    assert packages_list, "No packages to work with"
    assert len(packages_list) == len(set([p.full_name for p in packages_list
                                         ])), "Duplicates among packages"

    logging.info(
        "The following packages are going forward: %s",
        "\n".join([str(p) for p in packages_list]),
    )

    # Sort packages so that dependencies go first.
    self.packages = _GetSortedPackages(packages_list)

    if self.setup.with_build:
      package_names = [p.full_name for p in self.packages]
      self.cros_sdk.BuildPackages(package_names)

  def DoMagic(
      self,
      *,
      cdb_output_file: str = None,
      targets_output_file: str = None,
      build_output_dir: str = None,
      keep_going: bool = False,
  ) -> None:
    """Call generators one by one.

    |Prepare| should be called prior this method.

    Args:
      cdb_output_file: path to compile commands output.
      targets_output_file: path to gn targets output.
      build_output_dir: path to combined build dir output.
      keep_going: whether to fail if a process fails for a single package.
    """
    bad_packages: List[package_module.Package] = []
    for p in self.packages:
      try:
        p.Initialize()
      except Exception as e:
        bad_packages.append(p)
        if keep_going:
          logging.warning("Skipped with initialization failure: %s", e)
          continue
        raise e
    self.packages = [p for p in self.packages if p not in bad_packages]

    build_dir_conflicts: build_dir.FileConflicts = {}
    if build_output_dir:
      build_dir_conflicts = build_dir.BuildDirGenerator(self.setup).Generate(
          self.packages, build_output_dir)
      logging.info("Generated build dir: %s", build_output_dir)

    if cdb_output_file:
      cdb.CdbGenerator(
          self.setup,
          result_build_dir=build_output_dir,
          file_conflicts=build_dir_conflicts,
          keep_going=keep_going,
      ).Generate(self.packages, cdb_output_file)
      logging.info("Generated cdb file: %s", cdb_output_file)

    if targets_output_file:
      gn_targets.GnTargetsGenerator(
          self.setup,
          result_build_dir=build_output_dir,
          file_conflicts=build_dir_conflicts,
          keep_going=keep_going,
      ).Generate(self.packages, targets_output_file)
      logging.info("Generated targets file: %s", targets_output_file)

    logging.info("Done")
