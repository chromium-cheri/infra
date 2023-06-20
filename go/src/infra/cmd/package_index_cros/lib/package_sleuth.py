# Copyright 2022 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Searches for available packages and filters out unsupported."""

import json
import logging
from typing import Dict, List, NamedTuple, Set

from chromite.lib import portage_util
from chromite.lib.parser import package_info
from lib import cros_sdk
from lib import package as package_module
from lib import setup as setup_module


class SupportedUnsupportedPackages(NamedTuple):
  supported: List[package_module.Package]
  unsupported: List[str]


_PackageToDependenciesDict = Dict[str, List[package_module.PackageDependency]]


def _GetFilterDependencies(
    package: package_module.Package, available_packages_names: Set[str]
) -> List[package_module.PackageDependency]:
  """Returns filtered |package.dependencies| list.

  Filters dependencies as follows:
    * Removes package itself from the list.
    * Removes packages not listed in |available_packages_names|.
    * Removes packages with possible circular dependency.

  Args:
    package: package to filter dependencies.
    available_packages_names: set of allowed packages.

  Returns:
    List of filtered package dependencies.
  """

  def IsSupportedDependency(dep: package_module.PackageDependency) -> bool:
    # Filter package itself.
    if dep.name == package.full_name:
      return False

    # Filter unsupported or not queried dependencies.
    if dep.name not in available_packages_names:
      return False

    # Filter circular dependencies caused by PDEPEND.
    if len(dep.types) == 1 and "runtime_post" in dep.types:
      return False

    return True

  return [dep for dep in package.dependencies if IsSupportedDependency(dep)]


def _ExtractPackageName(full_package_name: str) -> str:
  """Returns package's name in the format of category/name.

  Parses |full_package_name| which can be a fully qualified package name with
  or without a version, e.g. chromeos-base/some_package-0.0.1-r100. Extracts
  just the package's category and name, e.g. chromeos-base/some_package.

  Args:
    full_package_name: simple of fully qualified package name.

  Returns:
    Package name as category/name.
  """
  return package_info.parse(full_package_name).atom


class PackageSleuth:
  """Handles requests to find packages."""

  def __init__(self, setup: setup_module.Setup):
    self.setup = setup
    self.overlays = portage_util.FindOverlays(
        overlay_type=portage_util.constants.BOTH_OVERLAYS,
        board=self.setup.board,
        buildroot=self.setup.cros_dir,
    )

  def ListPackages(
      self,
      *,
      packages_names: List[str] = None) -> SupportedUnsupportedPackages:
    """Build a list of packages.

    Builds a list of packages and their dependencies for given |packages_names|
    or for all available packages if |packages_names| is empty.

    Build a list of found unsupported packages as well.

    Args:
      packages_names: initial list of packages to sleuth.

    Returns:
      Two lists of supported and unsupported packages.
    """
    packages_names = packages_names or []

    packages = self._ListPackagesWithDeps(packages_names)

    supported_packages_names = {p.full_name for p in packages.supported}
    for package in packages.supported:
      package.dependencies = _GetFilterDependencies(package,
                                                    supported_packages_names)

    return packages

  def _ListPackagesWithDeps(
      self, packages_names: List[str]) -> SupportedUnsupportedPackages:
    """List packages with their dependencies recursively.

    Build a list of packages, their dependencies and dependencies' dependencies,
    and more until there is no more dependent packages.

    Args:
      packages_names: initial list of packages to sleuth.

    Returns:
      Two lists of supported and unsupported packages.
    """

    packages = SupportedUnsupportedPackages([], [])

    ebuilds = self._ListEbuilds(packages_names)
    dependencies = self._GetPackagesDependencies([
        e.package
        for e in ebuilds
        if package_module.GetPackageSupport(e, self.setup).is_supported()
    ])

    listed_packages = {e.package for e in ebuilds}
    # List of packages names to list taken from current dependencies that don't
    # have corresponding ebuild yet.
    packages_to_list = [
        package_name for package_name in dependencies
        if package_name not in listed_packages
    ]

    # Repeating while we have packages without ebuilds and newly found
    # dependencies without corresponding ebuild.
    while packages_to_list:
      # It's not necessary that |new_ebuilds| == |packages_to_list|. new_ebuilds
      # can be less or even empty.
      new_ebuilds = self._ListEbuilds(packages_to_list)
      if not new_ebuilds:
        break

      # TODO: Some packages need specific USE flag for emerge (e.g. arc-base
      # needs USE=arcpp or USE=arcvm). Without them emerge fails and cros_sdk
      # raises an exception.
      new_dependencies = self._GetPackagesDependencies([
          e.package
          for e in ebuilds
          if package_module.GetPackageSupport(e, self.setup).is_supported()
      ])

      ebuilds += new_ebuilds
      dependencies.update(new_dependencies)
      listed_packages.update({e.package for e in new_ebuilds})

      packages_to_list = [
          package_name for package_name in new_dependencies
          if package_name not in listed_packages
      ]

    for ebuild in ebuilds:
      package_supported = package_module.GetPackageSupport(ebuild, self.setup)
      if package_supported.is_unsupported():
        logging.warning("%s: Not supported: %s", ebuild.package,
                        package_supported.name)
        packages.unsupported.append(ebuild.package)
      else:
        packages.supported.append(
            package_module.Package(self.setup, ebuild,
                                   dependencies[ebuild.package]))

    return packages

  def _ListEbuilds(self,
                   packages_names: List[str] = None
                  ) -> List[portage_util.EBuild]:
    """Build list of ebuilds for packages.

    Build a list of ebuilds for given |packages_names| or all available ebuilds
    if |packages_names| is none or empty.

    The number of returned ebuilds may be less than the number of
    |packages_names|. E.g. there can be a miss if requested package is private
    and we fetching only public packages. Or if requested package is out of
    scope for given board.

    Args:
      packages_names: list of packages to look for ebuilds.

    Returns:
      List of ebuilds.
    """

    looking_for_all_packages = not packages_names
    ebuilds = []
    for o in self.overlays:
      ebuilds += portage_util.GetOverlayEBuilds(
          o, use_all=looking_for_all_packages, packages=packages_names)

    return ebuilds

  def _GetPackagesDependencies(
      self, packages_names: List[str]) -> _PackageToDependenciesDict:
    """Build a dictionary mapping packages names to their dependencies.

    The dictionary size is greater than given |packages_names|. Dependencies are
    also mapped with depth = 1.

    Args:
      packages_names: list of packages to get dependent packages.

    Returns:
      Dict of packages mapped to their dependencies.
    """

    return self._GetPackagesDependenciesDepgraph(packages_names)

  def _GetPackagesDependenciesDepgraph(
      self, packages_names: List[str]) -> _PackageToDependenciesDict:
    """Returns a dictionary mapping packages names to their dependencies.

    Looks for dependent packages via dependency tree.

    Args:
      packages_names: list of packages to get dependent packages.

    Returns:
      Dict of packages mapped to their dependencies.
    """

    deps_json = cros_sdk.CrosSdk(
        self.setup).GenerateDependencyTree(packages_names)
    deps_tree = json.loads(deps_json)

    package_to_deps = {}
    for package in deps_tree:
      deps = deps_tree[package]["deps"]
      package_name = _ExtractPackageName(package)
      package_to_deps[package_name] = [
          package_module.PackageDependency(
              _ExtractPackageName(d), deps[d]["deptypes"]) for d in deps
      ]

    # Check that all given packages have their deps fetched.
    assert not [
        package_name for package_name in packages_names
        if package_name not in package_to_deps
    ]

    return package_to_deps
