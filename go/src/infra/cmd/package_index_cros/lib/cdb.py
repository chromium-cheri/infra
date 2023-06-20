# Copyright 2022 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Generates compile database for package and moves it out of chroot."""

from collections import defaultdict
import filecmp
import json
import logging
import os
from typing import Dict, List, NamedTuple, Set

from lib import build_dir
from lib import cros_sdk
from lib import package as package_module
from lib import path_handler as path_handler_module
from lib import setup as setup_module


class _IncludePathOrder(NamedTuple):
  """POD with ordered include paths.

  Sort include args by interest:
  * local from {cros_dir}/src,
  * generated in {build_dir},
  * the rest of chroot paths.
  """

  local: Set[str]
  generated: Set[str]
  chroot: Set[str]


_CdbEntry = Dict[str, str]
_PackageToIncludeArgs = Dict[str, _IncludePathOrder]


class CdbException(Exception):
  """Indicates a failure while fixing Cdb."""


class DirectoryFieldException(CdbException,
                              package_module.PackagePathException):
  """Indicates a failure while resolving directory field."""


class FileFieldException(CdbException, package_module.PackagePathException):
  """Indicates a failure while resolving file field."""


class ArgumentsFieldException(CdbException,
                              package_module.PackagePathException):
  """Indicates a a failure while resolving command or arguments field."""


class OutputFieldException(CdbException, package_module.PackagePathException):
  """Indicates a failure while resolving output field."""


_CLANG_ADDITIONAL_ARGS = ["-stdlib=libc++"]


class Cdb:
  """Responsible for fixing paths in compile commands database."""

  def __init__(
      self,
      cdb_data: List[_CdbEntry],
      package: package_module.Package,
      setup: setup_module.Setup,
      package_to_include_args: _PackageToIncludeArgs,
      *,
      result_build_dir: str = None,
      file_conflicts: build_dir.FileConflicts = None,
  ):
    """Cdb constructor.

    Args:
      cdb_data: loaded of compile_commands.json for |package|.
      package: package to work with.
      setup: setup data (board, dirs, etc).
      package_to_include_args: maps packages to their include dirs. Is used to
        populate |package| dependencies' include paths.
      result_build_dir: path to result build dir simulating single result
        package.
      file_conflicts: maps original build artifacts in chroot dir that conflict
        between packages to corresponding artifacts in |result_build_dir|.

    Raises:
      CdbException: if dependency includes are missing.
    """
    self.data = cdb_data
    self.package = package
    self.setup = setup
    self.path_handler = path_handler_module.PathHandler(self.setup)
    if result_build_dir:
      self.build_dir = result_build_dir
    else:
      self.build_dir = self.package.build_dir
    self.file_conflicts = file_conflicts or {}

    for dep in self.package.dependencies:
      if dep.name not in package_to_include_args:
        raise CdbException(f"{self.package.full_name}: "
                           f"No include path for dependency: {dep.name}")

    self.package_to_include_args = package_to_include_args
    self.package_to_include_args[self.package.full_name] = _IncludePathOrder(
        set(), set(), set())

  def Fix(self) -> "Cdb":
    """Fix cdb entries.

    Applies the following fixes:
      * Substitute chroot paths with corresponding paths outside of chroot.
      * Substitute temp src paths with actual paths.
      * Add several clang args.

    Overwrites |self.data| field.

    Returns:
      Self instance.
    """
    if self.package.is_highly_volatile:
      logging.debug(
          "%s: Is highly volatile package. Not all checks performed",
          self.package.full_name,
      )

    if self.package.additional_include_paths:
      for include_path in self.package.additional_include_paths:
        logging.debug(
            "%s: Additional include path will be used: %s",
            self.package.full_name,
            include_path,
        )

    for entry in self.data:
      entry["directory"] = self._GetFixedDirectory(entry)

      entry["file"] = os.path.relpath(
          self._GetFixedFile(entry), entry["directory"])

      entry["command"] = " ".join(self._GetFixedArguments(entry))
      if "arguments" in entry:
        del entry["arguments"]

      if "output" in entry:
        entry["output"] = self._GetFixOutput(entry)

    return self

  def _GetFixedDirectory(self, entry: _CdbEntry) -> str:
    """Fix directory entry."""

    assert "directory" in entry, "Directory field is missing"

    directory = self.path_handler.FromChroot(entry["directory"])

    if directory != self.package.build_dir:
      raise DirectoryFieldException(
          self.package,
          "Directory field does not match build dir",
          directory,
          self.package.build_dir,
      )

    return self.build_dir

  def _GetFixedArguments(self, entry: _CdbEntry) -> List[str]:
    """Fix arguments entry."""

    # Each entry has either command or arguments. If it's arguments then
    # substitute it with command.
    assert ("arguments" in entry or
            "command" in entry), "Arguments and command field are missing"

    if "arguments" in entry:
      compiler, *arguments = entry["arguments"]
    else:
      compiler, *arguments = entry["command"].split(" ")

    # First argument is always a compiler.
    actual_arguments = [self._FixArgumentsCompiler(compiler)]
    actual_include_args = _IncludePathOrder(set(), set(), set())

    for arg in arguments:

      def Fixer(chroot_path: str) -> str:
        return self._FixPath(
            chroot_path,
            ignore_highly_volatile=True,
            ignore_generated=True,
            ignore_stable=True,
            ignorable_dirs=self.setup.ignorable_dirs,
        ).actual

      arg_prefix, actual_path = path_handler_module.FixPathInArgument(
          arg, Fixer)
      actual_arg = arg_prefix + actual_path

      if arg_prefix == "-I":
        # Put include path into corresponding ordered location.
        if actual_path.startswith(self.build_dir):
          # If actual_include_path.startswith(self.build_dir):
          # Build dir can be inside {src_dir}. So it comes before local.
          actual_include_args.generated.add(actual_arg)
        elif actual_path.startswith(self.setup.src_dir):
          actual_include_args.local.add(actual_arg)
        elif actual_path.startswith(
            self.setup.chroot.path) or actual_path.startswith(
                str(self.setup.chroot.out_path)):
          actual_include_args.chroot.add(actual_arg)
        else:
          raise NotImplementedError(f"Unexpected include path: {actual_path}")
      else:
        actual_arguments.append(actual_arg)

    # Args are fixed.

    if self.package.additional_include_paths:
      for include_path in self.package.additional_include_paths:
        actual_include_args.local.add("-I" + include_path)

    # Do not pass our dependencies up.
    self.package_to_include_args[self.package.full_name].local.update(
        actual_include_args.local)
    self.package_to_include_args[self.package.full_name].generated.update(
        actual_include_args.generated)

    for dep in self.package.dependencies:
      actual_include_args.local.update(
          self.package_to_include_args[dep.name].local)
      actual_include_args.generated.update(
          self.package_to_include_args[dep.name].generated)

    actual_arguments.extend(_CLANG_ADDITIONAL_ARGS)
    actual_arguments.extend(actual_include_args.local)
    actual_arguments.extend(actual_include_args.generated)
    actual_arguments.extend(actual_include_args.chroot)

    return actual_arguments

  def _GetFixedFile(self, entry: _CdbEntry) -> str:
    """Fix file entry."""

    assert "file" in entry, "File field is missing"

    temp_file, actual_file = self._FixPath(
        entry["file"], ignore_generated=True, ignore_highly_volatile=True)

    if temp_file != actual_file:
      if not os.path.isfile(temp_file) or not os.path.isfile(actual_file):
        logging.debug(
            "%s: Cannot verify if temp and actual file are the same: %s vs %s",
            self.package.full_name,
            temp_file,
            actual_file,
        )
      elif not filecmp.cmp(temp_file, actual_file):
        if self.package.is_highly_volatile:
          logging.debug(
              "%s: Temp and actual files differ. Possibly patches: %s vs %s",
              self.package.full_name,
              temp_file,
              actual_file,
          )
        else:
          raise FileFieldException(
              self.package,
              "Temp and actual file differ",
              temp_file,
              actual_file,
          )

    return actual_file

  def _GetFixOutput(self, entry: _CdbEntry) -> str:
    """Fix output entry."""

    assert "output" in entry, "Output field is missing"

    actual_file = self._FixPath(
        entry["output"], ignore_generated=True,
        ignore_highly_volatile=True).actual

    return actual_file

  def _FixPath(self, chroot_path: str,
               **ignore_args) -> path_handler_module.FixedPath:
    """Wraps |PathHandler.FixPathWithIgnores|.

     In addition to |FixPathWithIgnores|, moves path from |package.build_dir| to
     |self.result_build_dir|.

    Args:
      chroot_path: path to fix.
      **ignore_args: ignore options of |FixPathWithIgnores|.

    Returns:
      Fixed actual |chroot_path|.
    """
    fixed_path = self.path_handler.FixPathWithIgnores(
        chroot_path,
        self.package,
        conflicting_paths=self.file_conflicts,
        **ignore_args,
    )

    if fixed_path.actual.startswith(self.package.build_dir):
      return path_handler_module.FixedPath(
          fixed_path.original,
          path_handler_module.MovePath(fixed_path.actual,
                                       self.package.build_dir, self.build_dir),
      )
    return fixed_path

  def _FixArgumentsCompiler(self, compiler: str) -> str:
    if compiler.endswith("clang++"):
      return "clang++"
    elif compiler.endswith("clang"):
      return "clang"
    else:
      raise NotImplementedError(f"Unknown compiler: '{compiler}'")


class CdbGenerator:
  """Generates, fixes and merges compile databases for given packages."""

  def __init__(
      self,
      setup: setup_module.Setup,
      *,
      result_build_dir: str = None,
      file_conflicts: build_dir.FileConflicts = None,
      keep_going: bool = False,
  ):
    """CdbGenerator constructor.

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
    self.package_status = defaultdict(list)

  def _GenerateCdbForPackage(
      self,
      package: package_module.Package,
      packages_to_include_args: _PackageToIncludeArgs,
  ) -> Cdb:
    """Generate a cdb for given |package|."""

    cdb_str = cros_sdk.CrosSdk(self.setup).GenerateCompileCommands(
        path_handler_module.PathHandler(self.setup).ToChroot(package.build_dir))
    logging.debug("%s: Generated compile commands", package.full_name)

    cdb_data = json.loads(cdb_str)
    if not cdb_data:
      logging.error("%s: Compile commands are empty", package.full_name)

    return Cdb(
        cdb_data,
        package,
        self.setup,
        packages_to_include_args,
        result_build_dir=self.result_build_dir,
        file_conflicts=self.file_conflicts,
    )

  def _GenerateResultCdb(
      self, packages: List[package_module.Package]) -> List[_CdbEntry]:
    """Generates a single cdb for given |packages|.

    If fails to fix one of packages, the whole process fails unless |keep_going|
    was passed in constructor.

    Args:
      packages: list of packages to generate cdb for.

    Returns:
      List of fixed cdb entries.
    """

    result_cdb_data: List[_CdbEntry] = []

    packages_to_include_args: _PackageToIncludeArgs = {}
    for package in packages:
      try:
        cdb_data = (
            self._GenerateCdbForPackage(package,
                                        packages_to_include_args).Fix().data)
        result_cdb_data.extend(cdb_data)
      except (CdbException, package_module.PackagePathException) as e:
        self.package_status["failed_exception"].append(package.full_name)
        if self.keep_going:
          logging.error(
              "%s: Failed to fix compile commands: %s",
              package.full_name,
              e,
          )
        else:
          raise e
      self.package_status["success"].append(package.full_name)

    return result_cdb_data

  def Generate(self, packages: List[package_module.Package],
               result_cdb_file: str) -> None:
    """Generate, fix and merge compile databases for given |packages|.

    Args:
      packages: list of packages to get compile commands for.
      result_cdb_file: path to output compile commands file.

    Raises:
      CdbException or field specific exception if failed to fix cdb entry.
    """
    assert result_cdb_file

    result_cdb = self._GenerateResultCdb(packages)

    logging.info("Package CDB Statuses:\n%s",
                 json.dumps(self.package_status, indent=2))

    with open(result_cdb_file, "w") as output:
      json.dump(result_cdb, output, indent=2)
