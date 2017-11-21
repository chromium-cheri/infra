# Copyright 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
""" This is an incomplete implementation of a DEPS file parser.

Now only keys 'vars', 'deps', and 'deps_os' are taken care of.

TODO: support strict mode, 'target_os', 'target_os_only', 'use_relative_paths',
      both forms of recursion, both forms of hooks, 'allowed_hosts', etc.
"""
from collections import OrderedDict
import re

from libs.deps import dependency

# All supported OSes in DEPS file.
DEPS_OS_CHOICES = ('win', 'ios', 'mac', 'unix', 'android')
DEPS_CONDITION_START_MARKER = 'checkout_'


class DEPSLoader(object):

  def Load(self, repo_url, revision, deps_file):
    """Returns the raw content of the DEPS file if it exists, otherwise None.

    Args:
      repo_url (str): the url to the repo of the dependency. Eg., for skia,
          it is https://chromium.googlesource.com/skia.git.
      revision (str): the revision of the dependency.
      deps_file (str): the path to the DEPS file in the dependency.
    """
    raise NotImplementedError()


class VarImpl(object):

  def __init__(self, local_scope):
    self._local_scope = local_scope

  def Lookup(self, var_name):
    if var_name not in self._local_scope.get('vars', {}):
      raise KeyError('Var is not defined: %s' % var_name)
    return self._local_scope['vars'][var_name]


def IsDependencyConditionMet(dep, target_list):
  """For some dependency, there are some conditions.

  This function checks if the target_list meet those conditions.

  For example:
  'src-internal': {
    'url': 'https://chrome-internal.googlesource.com/chrome/src-internal.git@.',
    'condition': 'checkout_src_internal',
  }
  This means only src_internal checkout have this dependency.

  'src/third_party/wds/src': {
      'url': Var('chromium_git') + '/external/github.com/01org/wds' + '@' + '.',
      'condition': 'checkout_linux',
  }
  This means only linux platform checkout has this dependency.

  Args:
    dep (dict): Dependency dict with 'condition' field.
    target_list (list): A list of targets, for example ['win', 'linux',
    'src_interanl'].

  Return:
    Boolean to indicate whether the condition of this dependency is met.
  """
  if 'all' in target_list:
    return True

  if dep['condition'].startswith(DEPS_CONDITION_START_MARKER):
    target = dep['condition'][len(DEPS_CONDITION_START_MARKER):]
    if target in target_list:
      return True

  return False


def ParseDEPSContent(deps_content, keys=('deps',), target_list=('all',)):
  """Returns dependencies by parsing the content of chromium DEPS file.

  Args:
    deps_content (str): the content of a DEPS file. It is assumed to be trusted
        and will be evaluated as python code.
    keys (iterable): optional, an iterable (list, tuple) of keys whose values
        needed to be returned in the order as the given keys. Each key is a str.
        Default keys are 'deps' and 'deps_os'.

  Returns:
    A list of values corresponding to and in the order as the given keys.

  Example usage::

    Content of the DEPS file "/tmp/DEPS" is as below:
      vars = {
          'aRevision': '123a',
          'bRevision': '234b'
      }
      deps = {
          'src/a': 'https://a.git' + '@' + Var('aRevision'),
          'src/b': 'https://b.git' + '@' + Var('bRevision'),
      }
      deps_os = {
          'unix': {
              'src/c': 'https://c.git@123c',
          }
      }

    Sample code:
      from infra.libs.deps import deps_parser
      with open('/tmp/DEPS', 'r') as f:
        deps_content = f.read()
      deps_os, deps = deps_parser.ParseDEPSContent(
          deps_content, keys=['deps_os', 'deps'])

    Then ``deps_os`` and ``deps`` above are dicts as below:
      deps_os = {
          'unix': {'src/c': 'https://c.git@123c'}
      }
      deps = {
          'src/a': 'https://a.git@123a',
          'src/b': 'https://b.git@123b'
      }
  """
  local_scope = {
      'vars': {},
      'allowed_hosts': [],
      'deps': {},
      'deps_os': {},
      'include_rules': [],
      'skip_child_includes': [],
      'hooks': [],
  }
  var = VarImpl(local_scope)
  global_scope = {
      'Var': var.Lookup,
      'vars': {},
      'allowed_hosts': [],
      'deps': {},
      'deps_os': {},
      'include_rules': [],
      'skip_child_includes': [],
      'hooks': [],
  }
  exec deps_content in global_scope, local_scope

  # We assume that the returned values have the same order of input ``keys``.
  # So we used OrderedDict to maintain the order.
  key_to_deps = OrderedDict([(key, local_scope.get(key)) for key in keys])
  if 'deps' in key_to_deps:
    deps_with_targets = {}
    for dep_path, dep_content in key_to_deps['deps'].iteritems():
      if isinstance(dep_content, dict):
        if IsDependencyConditionMet(dep_content, target_list):
          deps_with_targets[dep_path] = dep_content['url']
      else:
        deps_with_targets[dep_path] = dep_content

    key_to_deps['deps'] = deps_with_targets

  return key_to_deps.values()


# TODO(crbug.com/674222): this function needs cleaning up. For example,
# passing all the individual parts of ``root_dep`` to the ``Load``
# method introduces tight coupling and fragility. Also the way the
# ``_CreateDependency`` function closes overthings but then needs to patch
# them up afterwards, rather than just making the changes right away.
def UpdateDependencyTree(root_dep, target_os_list, deps_loader):
  """Update the given dependency with its whole sub-dependency tree.

  Args:
    root_dep (dependency.Dependency): the root dependency.
    target_os_list (list): a list of str. Each string is a target OS and should
        be one of 'win', 'ios', 'mac', 'unix', 'android', or 'all'. If 'all',
        dependencies of all supported target OSes will be included.
    deps_loader (DEPSLoader): an instance of a DEPSLoader implementation.
  """

  def _NormalizeTargetOSName(target_os):
    os_name = target_os.lower()
    assert os_name in DEPS_OS_CHOICES, 'Target OS "%s" is invalid' % os_name
    return os_name

  if 'all' not in target_os_list:
    target_os_list = [_NormalizeTargetOSName(name) for name in target_os_list]

  deps_content = deps_loader.Load(
      root_dep.deps_repo_url, root_dep.deps_repo_revision, root_dep.deps_file)
  all_deps = ParseDEPSContent(deps_content, keys=['deps'],
                              target_list=target_os_list)[0]

  def _CreateDependency(path, repo_info):
    if path.endswith('/'):
      path = path[:-1]

    repo_url = repo_info
    revision = None
    if '@' in repo_info:
      # The dependency is pinned to some revision.
      repo_url, revision = repo_info.split('@')

    return dependency.Dependency(path, repo_url, revision, root_dep.deps_file)

  for path, repo_info in all_deps.iteritems():
    if repo_info is None:
      # The dependency is not needed for all the target os.
      continue

    sub_dep = _CreateDependency(path, repo_info)
    sub_dep.SetParent(root_dep)

    # TODO: go into the next level of dependency if needed.
