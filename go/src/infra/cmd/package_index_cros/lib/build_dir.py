# Copyright 2022 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Merges build dir with build artifacts from multiple packages."""

import filecmp
import logging
import os
import shutil
from typing import Dict, List

from lib import package as package_module
from lib import setup as setup_module

# Maps original file name to its copy name in build dir.
FileConflicts = Dict[str, str]

_IGNORED_EXTENSIONS = [
    ".gn",
    ".ninja",
    ".ninja.d",
    ".ninja_deps",
    ".ninja_log",
]


class _BuildDirMerger:
  """Merges build directories of given packages."""

  def __init__(self, setup: setup_module.Setup, result_build_dir):
    self.setup = setup
    self.result_build_dir = result_build_dir

    assert os.path.isdir(
        self.result_build_dir), "Result build dir does not exist"

  def Append(self, package: package_module.Package) -> FileConflicts:
    """Add |package|'s build dir to result one.

    Copies build files belonging to the package into |self.result_build_dir|.

    Args:
      package: a package to merge into resulting build dir.

    Returns:
      Dictionary of conflicting files (same result name, different content)
      mapping file's original name to a result name. The result name is composed
      like {dest_dir}/{package_name}_{filename}.
    """
    source_dest_conflicts = {}

    def CopyFile(source: str, dest: str) -> None:
      assert os.path.isfile(source), "Copying directory instead of file"

      if any([source.endswith(ext) for ext in _IGNORED_EXTENSIONS]):
        logging.debug("%s: ignore file: %s", package.full_name, source)
        return

      if os.path.exists(dest) and not filecmp.cmp(source, dest):
        dest = os.path.join(
            os.path.dirname(dest),
            package.package_info.name + "_" + os.path.basename(dest),
        )
        logging.debug(
            "%s: Copying conflicting file with package prefix: %s to %s",
            package.full_name,
            source,
            dest,
        )
        source_dest_conflicts[source] = dest
      shutil.copy2(source, dest)

    def CopyDir(source: str, dest: str) -> None:
      assert os.path.isdir(source), "Copying file instead of directory"

      for item in os.listdir(source):
        source_item = os.path.join(source, item)
        dest_item = os.path.join(dest, item)

        if os.path.isdir(source_item):
          if not os.path.isdir(dest_item):
            os.mkdir(dest_item)
          CopyDir(source_item, dest_item)
        elif os.path.isfile(source_item):
          CopyFile(source_item, dest_item)
        else:
          logging.debug(
              "%s: ignoring: %s (not valid file nor dir)",
              package.full_name,
              source_item,
          )

    CopyDir(package.build_dir, self.result_build_dir)
    return source_dest_conflicts


class BuildDirGenerator:
  """Merges build directories of given packages."""

  def __init__(self, setup: setup_module.Setup):
    self.setup = setup

  def _PrepareDir(self, result_build_dir: str) -> None:
    """Delete existing |result_build_dir| if exist. Create a new one."""

    if os.path.isdir(result_build_dir):
      logging.warning("Removing existing build dir: %s", result_build_dir)
      shutil.rmtree(result_build_dir)

    os.makedirs(result_build_dir)
    logging.debug("Build dir created: %s", result_build_dir)

  def Generate(self, packages: List[package_module.Package],
               result_build_dir: str) -> FileConflicts:
    """Generate single build dir for packages.

    Generate |result_build_dir| accumulating artifacts from |packages|'s build
    dirs.

    If |result_build_dir| exists, deletes the existing one and creates fresh
    empty dir.

    Args:
      packages: list of packages to be merged into |result_build_dir|.
      result_build_dir: path to the resulting build dir.

    Returns:
      Dictionary of conflicting files (same result name, different content)
      mapping file's original name to a result name. The result name is composed
      like {dest_dir}/{package_name}_{filename}.
    """
    assert result_build_dir

    self._PrepareDir(result_build_dir)

    merger = _BuildDirMerger(self.setup, result_build_dir)
    source_dest_conflicts = {}
    for package in packages:
      source_dest_conflicts.update(merger.Append(package))
      logging.debug(
          "Added %s to result build dir: %s",
          package.full_name,
          package.build_dir,
      )

    return source_dest_conflicts
