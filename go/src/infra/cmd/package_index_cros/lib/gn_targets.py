# Copyright 2022 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Generates gn targets json for package and moves it out of chroot."""

import filecmp
import json
import logging
import os
from typing import Any, Callable, Dict, List, Union

from lib import build_dir
from lib import cros_sdk
from lib import package as package_module
from lib import path_handler
from lib import setup as setup_module

# metadata field is a dictionary of different values
_GnTargetField = Union[bool, str, List[str], Dict[str, Any]]
_GnTargetEntry = Dict[str, _GnTargetField]
_GnTargetsData = Dict[str, _GnTargetEntry]


class TargetPathException(package_module.PackagePathException):
  """Exception to indicate failure while resolving paths for target."""


# Extensions of files that most likely generated and not exist.
_IGNORABLE_EXTENSIONS = [".typemap"]


class GnTargets:
  """Responsible for fixing targets."""

  def __init__(
      self,
      data: _GnTargetsData,
      package: package_module.Package,
      setup: setup_module.Setup,
      *,
      result_build_dir: str = None,
      file_conflicts: build_dir.FileConflicts = None,
  ):
    """Gn targets constructor.

    Args:
      data: loaded of gn_targets.json for |package|.
      package: package to work with.
      setup: setup data (board, dirs, etc).
      result_build_dir: path to result build dir simulating single result
        package.
      file_conflicts: maps original build artifacts in chroot dir that conflict
        between packages to corresponding artfacts in |result_build_dir|.
    """
    self.data = data
    self.package = package
    self.setup = setup
    self.fields_to_resolve = {
        "args": GnTargets._FixArgsField,
        "cflags": GnTargets._FixArgList,
        "cflags_c": GnTargets._FixArgList,
        "cflags_cc": GnTargets._FixArgList,
        "include_dirs": GnTargets._FixPathList,
        "inputs": GnTargets._FixInputsField,
        "ldflags": GnTargets._FixArgList,
        "lib_dirs": GnTargets._FixPathList,
        "output_patterns": GnTargets._FixOutputPatternsField,
        "outputs": GnTargets._FixOutputsField,
        "response_file_contents": GnTargets._FixPathList,
        "sources": GnTargets._FixSourcesField,
        "script": GnTargets._FixScriptField,
    }
    self.path_handler = path_handler.PathHandler(self.setup)
    if result_build_dir:
      self.build_dir = result_build_dir
    else:
      self.build_dir = self.package.build_dir

    self.file_conflicts = file_conflicts or {}

  def Fix(self) -> "GnTargets":
    """Go through targets and their fields, fix what you can.

    Overwrites |self.data| field.

    Returns:
      Self instance.
    """

    for target in self.data:
      for field in self.data[target]:
        if field in self.fields_to_resolve:
          self.data[target][field] = self.fields_to_resolve[field](
              self, self.data[target][field])
    return self

  def _FixScriptField(self, script_file: str) -> str:
    """Fix script file path. Ensure it exist and is the same as |script_file|.

    Args:
      script_file: path to a script file.

    Raises:
      TargetPathException: if actual script file not found.
      TargetPathException: if temp and actual script files have different data.

    Returns:
      Fixed script path.
    """
    temp_script_file, actual_script_file = self.path_handler.FixPath(
        script_file, self.package, conflicting_paths=self.file_conflicts)
    if temp_script_file == actual_script_file:
      return actual_script_file

    if not filecmp.cmp(temp_script_file, actual_script_file):
      if self.package.is_highly_volatile:
        logging.debug(
            "%s: Temp and actual scripts differ. Possibly patches: %s vs %s",
            self.package.full_name,
            temp_script_file,
            actual_script_file,
        )
      else:
        raise TargetPathException(
            self.package,
            "Temp and actual scripts differ",
            temp_script_file,
            actual_script_file,
        )

    return actual_script_file

  def _FixArgsField(self, args_list: List[str]) -> List[str]:
    return self._FixArgList(args_list)

  def _FixSourcesField(self, path_list: List[str]) -> List[str]:
    return self._FixPathList(path_list)

  def _FixInputsField(self, path_list: List[str]) -> List[str]:
    return self._FixPathList(path_list)

  def _FixOutputsField(self, path_list: List[str]) -> List[str]:
    return self._FixPathList(path_list)

  def _FixOutputPatternsField(self, pattern_list: List[str]) -> List[str]:
    # File name is not actual file, but some pattern. Let's fix it's directory
    # instead.
    fixed_pattern_dirs = self._FixPathList(
        [os.path.dirname(p) for p in pattern_list])
    return [
        os.path.join(dir, os.path.basename(pattern))
        for dir, pattern in zip(fixed_pattern_dirs, pattern_list)
    ]

  def _FixPathList(self, path_list: List[str]) -> List[str]:
    return [self._FixPath(path).actual for path in path_list]

  def _FixArgList(self, args_list: List[str]) -> List[str]:
    """Fixes a list of arbitrary arguments.

    Arguments string may contain inner arguments, separated with ',', ':' or
    whitespace.

    Args:
      args_list: list of arguments to fix.

    Returns:
      List of fixed arguments.
    """

    # Split each argument in the list by comma, then by colon, then by
    # whitespace. Fix split argument separately, then join them back to get
    # fixed actual arg.
    def FixWithSeparator(arg: str, separator: str, fixer: Callable[[str], str]):
      fixed_split_args = [
          fixer(split_arg) for split_arg in arg.split(separator)
      ]
      return separator.join(fixed_split_args)

    def FixWhiteSpaceSeparator(arg: str) -> str:
      return FixWithSeparator(arg, " ", self._FixArg)

    def FixWithColonSeparator(arg: str) -> str:
      return FixWithSeparator(arg, ":", FixWhiteSpaceSeparator)

    def FixWithCommaSeparator(arg: str) -> str:
      return FixWithSeparator(arg, ",", FixWithColonSeparator)

    actual_arg_list = []
    for arg in args_list:
      actual_arg_list.append(FixWithCommaSeparator(arg))

    return actual_arg_list

  def _FixArg(self, arg: str) -> str:

    def Fixer(chroot_path: str) -> str:
      return self._FixPath(chroot_path).actual

    arg_prefix, actual_path = path_handler.FixPathInArgument(arg, Fixer)
    return arg_prefix + actual_path

  def _FixPath(self, chroot_path: str) -> path_handler.FixedPath:
    """Wraps |PathHandler.FixPathWithIgnores|.

    Fixes |chroot_path| with all ignores set and moves path from
    |package.build_dir| to |self.result_build_dir|.

    Args:
      chroot_path: path to fix.

    Returns:
      Fixed actual |chroot_path|.
    """
    fixed_path = self.path_handler.FixPathWithIgnores(
        chroot_path,
        self.package,
        conflicting_paths=self.file_conflicts,
        ignore_highly_volatile=True,
        ignore_generated=True,
        ignore_stable=True,
        ignorable_dirs=self.setup.ignorable_dirs,
        ignorable_extensions=_IGNORABLE_EXTENSIONS,
    )

    if fixed_path.actual.startswith(self.package.build_dir):
      return path_handler.FixedPath(
          fixed_path.original,
          path_handler.MovePath(fixed_path.actual, self.package.build_dir,
                                self.build_dir),
      )
    return fixed_path


class GnTargetsMergeException(Exception):
  """Exception to indicate failure while merging gn targets."""


def _MergeLists(existing_list: List[str], new_list: List[str],
                field_name: str) -> List[str]:
  # pylint: disable=unused-argument
  return existing_list + [
      element for element in new_list if element not in existing_list
  ]


def _IgnoreNewData(existing_data: Any, new_data: Any, field_name: str) -> Any:
  # pylint: disable=unused-argument
  return existing_data


class GnTargetsMerger:
  """Responsible for merging targets."""

  def __init__(self):
    self.data = {}
    self.fields_to_resolve = {
        "all_dependent_configs": _MergeLists,
        "args": _IgnoreNewData,
        "defines": _MergeLists,
        "deps": _MergeLists,
        "cflags": _MergeLists,
        "cflags_c": _MergeLists,
        "cflags_cc": _MergeLists,
        "configs": _MergeLists,
        "include_dirs": _MergeLists,
        "inputs": _MergeLists,
        # Metadata structure varies between targets but not much between
        # packages with the same target. It should be safe to keep the first
        # metadata and ignore the rest.
        "metadata": _IgnoreNewData,
        "ldflags": _MergeLists,
        "lib_dirs": _MergeLists,
        "libs": _MergeLists,
        "outputs": _MergeLists,
        "sources": _MergeLists,
        # Scripts from different packages differ only in path but use the same
        # file. It should be safe to keep the first script and ignore the rest.
        "script": _IgnoreNewData,
        # Everything else shall be either unique or equal.
    }

  def Append(self, new_targets: GnTargets) -> None:
    """Add targets from |new_targets| to existing ones.

    Args:
      new_targets: gn targets to be merged.

    Raises:
      GnTargetsMergeException: if finds a field to merge without resolver.
    """

    for target in new_targets.data:
      if target not in self.data:
        # Brand new target. Nothing to merge.
        self.data[target] = new_targets.data[target]
        continue

      logging.debug(
          "%s: Merging existing target: %s",
          new_targets.package.full_name,
          target,
      )

      for field in new_targets.data[target]:
        if field not in self.data[target]:
          # Brand new field. Nothing to merge.
          self.data[target][field] = new_targets.data[target][field]
          continue

        field_data = self.data[target][field]
        new_field_data = new_targets.data[target][field]

        if field_data == new_field_data:
          # Fields equal. Nothing  to merge.
          continue

        logging.debug(
            "%s: %s: Merging existing field: %s",
            new_targets.package.full_name,
            target,
            field,
        )

        if field not in self.fields_to_resolve:
          raise GnTargetsMergeException(f"{new_targets.package.full_name}: "
                                        f"Unknown '{field}' in '{target}'")

        self.data[target][field] = self.fields_to_resolve[field](field_data,
                                                                 new_field_data,
                                                                 field)


class RootDirException(package_module.PackagePathException):
  """Indicates troubles with root dir."""


class GnTargetsGenerator:
  """Generates and fixes output of gn desc command generating gn targets."""

  def __init__(
      self,
      setup: setup_module.Setup,
      *,
      result_build_dir: str = None,
      file_conflicts: build_dir.FileConflicts = None,
      keep_going: bool = False,
  ):
    """GnTargetsGenerator constructor.

    Args:
      setup: setup data (board, dirs, etc).
      result_build_dir: path to result build dir simulating single result
        package.
      file_conflicts: maps original build artifacts in chroot dir that conflict
        between packages to corresponding artifacts in |result_build_dir|.
      keep_going: do not fail if one of packages fails.
    """
    self.setup = setup
    self.result_build_dir = result_build_dir
    self.file_conflicts = file_conflicts or {}
    self.keep_going = keep_going

  def _FindRootDir(self, package: package_module.Package) -> str:
    """Find a dir from which it's possible to generate gn targets.

    Args:
      package: a package to find its root dir.

    Returns:
      Path to the rood dir.

    Raises:
      RootDirException: if cannot find the root dir.
    """

    for src_match in package.src_dir_matches:
      if os.path.isfile(os.path.join(src_match.temp, ".gn")):
        return src_match.temp

    raise RootDirException(package, "Cannot find root dir")

  def _GenerateTargetsForPackage(self,
                                 package: package_module.Package) -> GnTargets:
    """Generate and fix targets for a single package."""

    handler = path_handler.PathHandler(self.setup)
    chroot_targets_root_dir = handler.ToChroot(self._FindRootDir(package))
    chroot_build_dir = handler.ToChroot(package.build_dir)
    targets_str = cros_sdk.CrosSdk(self.setup).GenerateGnTargets(
        chroot_targets_root_dir, chroot_build_dir)
    targets_str = targets_str[targets_str.find("{"):targets_str.rfind("}") + 1]
    logging.debug("%s: Generated targets", package.full_name)

    targets_data = json.loads(targets_str)
    if not targets_data:
      logging.error("%s: gn targets are empty", package)

    return GnTargets(
        targets_data,
        package,
        self.setup,
        result_build_dir=self.result_build_dir,
        file_conflicts=self.file_conflicts,
    )

  def _GenerateResultTargets(
      self, packages: List[package_module.Package]) -> _GnTargetsData:
    """Generate, fix and merge gn targets for given |packages|.

    Args:
      packages: list of packages to fix and merge.

    Returns:
      Fixed and merged gn targets.
    """

    result_targets = GnTargetsMerger()

    for package in packages:
      try:
        new_targets = self._GenerateTargetsForPackage(package).Fix()
        result_targets.Append(new_targets)
        logging.debug("%s: targets merged", package.full_name)
      except (
          TargetPathException,
          GnTargetsMergeException,
          package_module.PackagePathException,
      ) as e:
        if self.keep_going:
          logging.error("%s: Failed to fix gn targets: %s", package.full_name,
                        e)
        else:
          raise e

    return result_targets.data

  def Generate(self, packages: List[package_module.Package],
               result_targets_file: str) -> None:
    """Generate, fix and merge gn targets for given packages.

    Args:
      packages: list of packages to get gn targets for.
      result_targets_file: path to output gn targets file.

    Raises:
      RootDirException: if cannot find the root dir.
      TargetPathException: if failed to fix a target.
    """
    assert result_targets_file

    result_targets = self._GenerateResultTargets(packages)

    with open(result_targets_file, "w") as output:
      json.dump(result_targets, output, indent=2)
