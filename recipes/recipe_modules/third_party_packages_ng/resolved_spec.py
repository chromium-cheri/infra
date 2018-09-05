# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from .cipd_spec import CIPDSpec


def parse_name_version(name_version):
  """Parses a package 'name', or 'name@version'.

  Returns (name, version). If the input was just 'name' then the version is
  'latest'.
  """
  if '@' in name_version:
    name, version = name_version.split('@')
  else:
    name, version = name_version, 'latest'
  return name, version


def platform_for_host(api):
  """This returns a cipd platform name for the current host, derived from the
  `platform` recipe_module.
  """
  return '%s-%s' % (
    {
      'win': 'windows',
      'linux': 'linux',  # not actually used, but for completeness
      'mac': 'mac',
    }[api.platform.name],
    {
      ('intel', 32): '386',
      ('intel', 64): 'amd64',
    }[api.platform.arch, api.platform.bits]
  )


def tool_platform(api, platform, _spec_pb):
  """Returns the target platform for tools needed to build the provided
  `platform`. E.g. if we're targetting `linux-x86` the toolchain might be
  `linux-amd64`, regardless of the host platform (because we use docker to build
  for linux-x86, and so the tools need to run in the docker container).

  When not cross-compiling, this returns a cipd platform name for the current
  host, derived from the `platform` recipe_module.
  """
  if platform.startswith('linux-'):
    # TODO(iannucci): When we can control the toolchains more precisely in
    # `spec_pb`, make this contingient on the selection of dockcross. Until
    # then, hardcode the doccross host type.
    return 'linux-amd64'
  return platform_for_host(api)


class ResolvedSpec(object):
  """The ResolvedSpec represents a version of the Spec protobuf message, but
  resolved for a single target platform (e.g. "windows-amd64").

  It has helper methods and properties to read the resolved data.
  """
  def __init__(self, api, name, platform, base_path, spec, deps,
               unpinned_tools):
    self._api = api

    self._name = name                     # Name of the package
    self._platform = platform             # Platform resolved for
    # Path to the directory containing the package definition folder
    self._base_path = base_path
    self._spec_pb = spec                  # spec_pb2.Spec
    self._deps = deps                     # list[ResolvedSpec]
    self._unpinned_tools = unpinned_tools # list[ResolvedSpec]

  @property
  def name(self):
    return self._name

  @property
  def base_path(self):
    return self._base_path

  @property
  def tool_platform(self):
    return tool_platform(self._api, self._platform, self._spec_pb)

  @staticmethod
  def _assert_resolve_for(condition):
    assert condition, 'Impossible; _resolve_for should have caught this'

  @property
  def pb(self):
    return self._spec_pb

  @property
  def create(self):
    self._assert_resolve_for(len(self.pb.create) == 1)
    return self.pb.create[0]

  @property
  def source(self):
    pb = self.create.source
    method = pb.WhichOneof("method")
    self._assert_resolve_for(method is not None)
    self._assert_resolve_for(method in ('git', 'cipd', 'script'))
    return method, getattr(pb, method), pb

  @property
  def host_dir(self):
    """Path to the folder containing this spec on the host (i.e. not the
    version copied into the checkout)."""
    return self._base_path.join(self.name)

  @property
  def platform(self):
    return self._platform

  @property
  def unpinned_tools(self):
    return self._unpinned_tools

  @property
  def pinned_tool_info(self):
    for t in self.create.build.tool:
      yield parse_name_version(t)

# @property
# def deps(self):
#   return self._deps
#
  @property
  def all_possible_deps(self):
    for dep in self._deps:
      for subdep in dep.all_possible_deps:
        yield subdep
      yield dep
    # these are unpinned tools we may have to build.
    for tool in self._unpinned_tools:
      for subdep in tool.all_possible_deps:
        yield subdep
      yield tool

  def cipd_spec(self, version):
    # TODO(iannucci): check for prefixes starting/ending with '/'
    pkg_name = '%s/%s/%s' % (self.pb.upload.pkg_prefix,
                             self.name, self.platform)
    patch_ver = self.create.source.patch_version
    tag = 'version:%s%s' % (version, '.'+patch_ver if patch_ver else '')
    return CIPDSpec(self._api, pkg_name, tag)

  def __cmp__(self, other):
    if self is other:
      return 0

    # self < other if other depends on self, OR
    #              if other uses self as a tool
    if self in other.all_possible_deps:
      return -1

    # self > other if self depends on other, OR
    #              if self uses other as a tool
    if other in self.all_possible_deps:
      return 1

    # otherwise self ~= other
    return 0
