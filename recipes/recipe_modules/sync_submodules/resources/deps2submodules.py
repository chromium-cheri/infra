#!/usr/bin/python
# Copyright (c) 2012 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Read DEPS and use the information to update git submodules"""

import argparse
import logging
import os
import re
import subprocess
import sys

from collections import OrderedDict
from deps_utils import GetDepsContent


SHA1_RE = re.compile(r'[0-9a-fA-F]{40}')
SHA1_REF_RE = re.compile(r'^([0-9a-fA-F]{40})\s+refs/[\w/]+\s*')


def SanitizeDeps(submods_list, path_prefix):
  """
  Look for conflicts (primarily nested submodules) in submodule data.  In the
  case of a conflict, the higher-level (shallower) submodule takes precedence.
  Modifies the submods argument in-place.
  """
  ret_list = []
  for submods in submods_list.iteritems():
    ret = {}
    for name, value in submods.iteritems():
      if not name.startswith(path_prefix):
        logging.warning('Dropping submodule "%s", because it is outside the '
                        'working directory "%s"', name, path_prefix)
        continue
      # Strip the prefix from the submodule name.
      name = name[len(path_prefix):]

      parts = name.split('/')[:-1]
      while parts:
        may_conflict = path_prefix + '/'.join(parts)
        if may_conflict in submods:
          logging.warning('Dropping submodule "%s", because it is nested in '
                          'submodule "%s"', name, may_conflict)
          break
        parts.pop()
      else:
        ret[name] = value
    ret_list.append(ret)
  return ret_list

def _addPrefixToDepname(dep_name, prefix_path="."):
  """
  Fix the dep_name path by adding a prefix path
  """
  return os.path.normpath(os.path.join(prefix_path, dep_name))

def _getRecurseDepsFilePaths(deps_content, recurse_deps_dir, prefix_path="."):
  """
  Fix recurse deps name if deps_content using relative paths. Collect
  the path to each recurse deps file.

  Return: { dep_name : path_to_dep_file, ... }
  """
  recursedeps = deps_content[6] # recursedeps
  recursedeps_path_dict = {} # { dep_name: path_to_dep_file, ...}
  for dep in recursedeps:
    depname = dep
    depsfilename = 'DEPS'
    if isinstance(dep, tuple): # (depname, depsfilename)
      depname = dep[0]
      depsfilename = dep[1]
    if deps_content[7]: # use_relative_paths
      depname = _addPrefixToDepname(depname, prefix_path)
    dep_file_path = os.path.join(os.path.dirname(recurse_deps_dir),
                                 depname, depsfilename)
    recursedeps_path_dict[depname] = dep_file_path
  return recursedeps_path_dict

def CollateCurrentDeps(deps_content, prefix_path="."):
  """
  Take the output of deps_utils.GetDepsContent and return a hash of:

  { submod_name : [ [ submod_os, ... ], submod_url, submod_sha1 ], ... }
  """
  spliturl = lambda x: list(x.partition('@')[0::2]) if x else [None, None]
  submods = {}
  # Non-OS-specific DEPS always override OS-specific deps. This is an interim
  # hack until there is a better way to handle OS-specific DEPS.
  for (deps_os, val) in deps_content[1].iteritems():
    for (dep, url) in val.iteritems():
      fix_dep_name = _addPrefixToDepname(dep, prefix_path=prefix_path)
      submod_data = submods.setdefault(fix_dep_name, [[]] + spliturl(url))
      submod_data[0].append(deps_os)
  for (dep, url) in deps_content[0].iteritems():
    fix_dep_name = _addPrefixToDepname(dep, prefix_path=prefix_path)
    submods[fix_dep_name] = [['all']] + spliturl(url)
  return submods

def CollateDeps(deps_file, enable_recursedeps=False, recurse_deps_dir=None):
  """
  Collate submodules by taking the output of deps_utils.GetDepsContent for
  deps_file and its recurse deps files.
  Return a list of hashes from top recurse deps level to bottom level:

  [
   { submod_name : [ [ submod_os, ... ], submod_url, submod_sha1 ], ... },
   { submod_name : [ [ submod_os, ... ], submod_url, submod_sha1 ], ... },
   ...
  ]
  """
  deps_content = GetDepsContent(deps_file)
  submods = CollateCurrentDeps(deps_content)

  submods_list = []
  submods_list.append(submods)
  if not enable_recursedeps:
    return submods_list

  recursedeps_dict = _getRecurseDepsFilePaths(deps_content, recurse_deps_dir)
  while recursedeps_dict: # Breadth first going through each recurse deps level
    submods = []
    next_recursedeps_dict = {}
    for dep_name, dep_file_path in recursedeps_dict.iteritems():
      recurse_deps_file_content = GetDepsContent(dep_file_path)
      fix_next_recursedeps_dict = _getRecurseDepsFilePaths(
          recurse_deps_file_content, recurse_deps_dir, prefix_path=dep_name)
      next_recursedeps_dict.update(fix_next_recursedeps_dict)
      prefix = "."
      if recurse_deps_file_content[7]: # use_relative_paths
        prefix = dep_name
      submods.update(CollateCurrentDeps(recurse_deps_file_content,
                                        prefix_path=prefix))
    recursedeps_dict = next_recursedeps_dict
    submods_list.append(submods)

  return submods_list


def AddExtraSubmodules(deps, extra_submodules):
  """
  Adds extra submodules to the list of deps.

  extra_submodules is a list of 'path=url' strings, where path is relative to
  the parent directory, and url is the URL of a git repository.
  """
  for extra_submodule in extra_submodules:
    path, url = extra_submodule.split('=', 2)

    sha1 = ResolveRef(url, 'refs/heads/master')
    if sha1 is None:
      continue

    deps[path] = (['all'], url, sha1)

  return deps


def ResolveRef(url, ref):
  """
  Queries a remote git repository at url for the sha1 hash of the given ref.
  """
  if ref.startswith('origin/'):
    ref = ref[7:]

  output = subprocess.check_output(['git', 'ls-remote', url, ref])
  match = SHA1_REF_RE.match(output)
  if not match:
    logging.warning('Could not resolve ref %s for %s', ref, url)
    return None
  sha1 = match.group(1)
  logging.info('Resolved %s for %s to %s', ref, url, sha1)
  return sha1


def WriteGitmodules(submods_list):
  """
  Take the output of CollateDeps, use it to write a .gitmodules file and
  return a map of submodule name -> sha1 to be added to the git index.
  """
  adds = OrderedDict()
  with open('.gitmodules', 'w') as fh:
    for submods in submods_list:
      for name, (os_name, url, sha1) in sorted(submods.iteritems()):
        if not url:
          continue

        if url.startswith('svn://'):
          logging.warning('Skipping svn url %s', url)
          continue

        print >> fh, '[submodule "%s"]' % name
        print >> fh, '\tpath = %s' % name
        print >> fh, '\turl = %s' % url
        print >> fh, '\tos = %s' % ','.join(os_name)

        if not sha1:
          sha1 = 'master'

        # Resolve the ref to a sha1 hash.
        if not SHA1_RE.match(sha1):
          sha1 = ResolveRef(url, sha1)
          if sha1 is None:
            continue

        logging.info('Added submodule %s revision %s', name, sha1)
        adds.pop(name, None)
        adds[name] = sha1
  subprocess.check_call(['git', 'add', '.gitmodules'])
  return adds


def RemoveObsoleteSubmodules():
  """
  Delete from the git repository any submodules which aren't in .gitmodules.
  """
  lsfiles = subprocess.check_output(['git', 'ls-files', '-s'])
  for line in lsfiles.splitlines():
    if not line.startswith('160000'):
      continue
    _, _, _, path = line.split()

    cmd = ['git', 'config', '-f', '.gitmodules',
           '--get-regexp', 'submodule\..*\.path', '^%s$' % path]
    try:
      with open(os.devnull, 'w') as nullpipe:
        subprocess.check_call(cmd, stdout=nullpipe)
    except subprocess.CalledProcessError:
      subprocess.check_call(['git', 'update-index', '--force-remove', path])


def main():
  logging.basicConfig(level=logging.INFO)
  parser = argparse.ArgumentParser()
  parser.add_argument('--path-prefix',
                      default=os.path.basename(os.getcwd()) + '/',
                      help='Ignore any dep outside this prefix. DEPS files can '
                      "specify dependencies in the repo's parent directory, "
                      'so the default here is to ignore anything outside the '
                      "current directory's basename")
  parser.add_argument('--extra-submodule',
                      action='append', default=[],
                      help='path and URL of an extra submodule to add, '
                      'separated by an equals sign')
  parser.add_argument('deps_file', default='DEPS', nargs='?')
  parser.add_argument('--enable-recursedeps', defalt=False,
                      help='Collate submodules also for recursedeps')
  parser.add_argument('--recurse-deps-dir', defalt=None,
                      help='Collate submodules also for recursedeps')
  options = parser.parse_args()

  if not options.path_prefix.endswith('/'):
    parser.error("--path-prefix '%s' must end with a '/'" % options.path_prefix)

  deps_list = CollateDeps(options.deps_file,
                          enable_recursedeps=options.enable_recursedeps,
                          recurse_deps_dir=options.recurse_deps_dir)
  extra_deps = AddExtraSubmodules(deps_list[0], options.extra_submodule)
  deps_list[0].update(extra_deps)
  deps_list = SanitizeDeps(deps_list, options.path_prefix)

  adds = WriteGitmodules(deps_list)
  RemoveObsoleteSubmodules()
  for submod_path, submod_sha1 in adds.iteritems():
    subprocess.check_call(['git', 'update-index', '--add',
                           '--cacheinfo', '160000', submod_sha1, submod_path])
  return 0


if __name__ == '__main__':
  sys.exit(main())
