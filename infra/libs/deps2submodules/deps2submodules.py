"""Converts repo dependencies in DEPS into Git submodules.

This module was cloned from the similarly named "resource" of the
sync_submodules recipe module, in order to make it reusable by other
code, and with the plan/expectation that the original should soon be
retired, and its caller use this shared version instead (keep it DRY).

This version of the code uses an instance of the Repo class (from the
infra.libs.git2 package), so it does not require a Git clone with a work
tree, and it doesn't care what its current directory is.
"""

import collections
import logging
import os
import re

from infra.libs.deps2submodules.deps_utils import ExtractUrl
from infra.libs.deps2submodules.deps_utils import EvalDepsContent
from infra.libs.git2 import CalledProcessError

# TODO: move to git2/data and import here
SHA1_RE = re.compile(r'[0-9a-fA-F]{40}')

SubmodData = collections.namedtuple('SubmodData', 'url,sha1')

LOGGER = logging.getLogger(__name__)

class Deps2Submodules(object):
  """Parsed/structured representation of DEPS, that can render as submodules.

  Usage: invoke Evaluate() once, and then UpdateSubmodules() as many
  times as desired to reify the resulting gitlinks and .gitmodules
  file into the given repo.
  """

  def __init__(self, deps_contents, repo, path_prefix, extra_submodules=None):
    self._deps_contents = deps_contents # content of DEPS, as a string
    self._repo = repo
    self._path_prefix = path_prefix
    self._named_deps = extra_submodules or []
    self._known_refs = {}       # a cache of refs we have resolved
    self._deps_list = None      # to be computed by Evaluate()


  def _Sanitize(self, submods, disable_path_prefix=False):
    """Resolves conflicts (primarily nested submodules) in submodule data.

    A conflict occurs when one submodule's path is a prefix of
    another's, meaning that the latter is a proper subset of the
    former.  The conflict is resolved by ignoring the submodule with
    the smaller subset.

    If disable_path_prefix is True, won't check or strip submodule prefix.
    """
    ret = {}
    for name, value in submods.iteritems():
      if not disable_path_prefix and not name.startswith(self._path_prefix):
        # Won't check prefix if disabled path_prefix
        LOGGER.warn('Dropping submodule "%s", because it is outside the '
                    'working directory "%s"', name, self._path_prefix)
        continue

      prefix = self._path_prefix
      if disable_path_prefix:
        prefix = name.split('/')[0] + '/'
      # Strip the prefix from the submodule name.
      name_strip_prefix = name[len(prefix):]
      if not disable_path_prefix:
        # If enable path_prefix, submodule name should be stripped prefix
        name = name_strip_prefix

      parts = name_strip_prefix.split('/')[:-1]
      while parts:
        may_conflict = prefix + '/'.join(parts)
        if may_conflict in submods:
          LOGGER.warn('Dropping submodule "%s", because it is nested in '
                      'submodule "%s"', name, may_conflict)
          break
        parts.pop()
      else:
        ret[name] = value
    return ret


  def CollateCurrentDeps(self, deps, prefix_path='.'):
    """Collects one set of deps.

    Returns a dict mapping submodule path/name to its information (encapsuled in
    a SubmodData tuple).
    """

    # TODO: no-op for now; this becomes relevant when recurse-deps processing
    # is (re-)introduced.
    prepend = lambda fname, prefix: os.path.normpath(
        os.path.join(prefix, fname))

    def make_submod_datum(dep):
      if dep is None:
        return None
      pinned_url = ExtractUrl(dep)
      if not pinned_url:
        return None
      url, hsh = tuple(pinned_url.partition('@')[0::2])
      return SubmodData(url=url, sha1=hsh)

    submods = {}
    # Non-OS-specific DEPS always override OS-specific deps. This is an interim
    # hack until there is a better way to handle OS-specific DEPS.
    #
    # The deps_sources list will have either 1 or 2 items.  If we have an entry
    # for "unix" in deps_os, we include that.  And then we always include the
    # (non-O/S-specific) plain deps.
    #
    deps_sources = []
    unix_deps = deps['deps_os'].get('unix')
    if unix_deps:
      deps_sources.append(unix_deps)
    deps_sources.append(deps['deps'])
    for deps_dict in deps_sources:
      for (path, dep) in deps_dict.iteritems():
        submod_datum = make_submod_datum(dep)
        if not submod_datum:
          continue
        dep_name = prepend(path, prefix_path)
        submods[dep_name] = submod_datum
    return submods


  def _FormatNamedDeps(self):
    """Formats explicitly named deps.

    These are in addition to the deps found in the DEPS file.
    """
    submodules = {}
    for dep in self._named_deps:
      path, url = dep.split('=', 2)
      sha1 = self._ResolveRef(url, 'refs/heads/master')
      submodules[path] = SubmodData(url=url, sha1=sha1)
    return submodules


  def Evaluate(self):
    # Collect deps info from content of original DEPS file
    submods = self.CollateCurrentDeps(EvalDepsContent(self._deps_contents))
    # Add "hard-coded" (psuedo-)deps passed in explicitly
    submods.update(self._FormatNamedDeps())

    # TODO: implement recurse-deps (and _Sanitize() them too).  For
    # now, no one is using it.  Thus at the moment _deps_list has exactly
    # one item.
    self._deps_list = [self._Sanitize(submods)]


  # NB: this method resolves a symbolic ref as of the *current* time when this
  # code runs, rather than at the time the ref appeared in a DEPS file.  Usually
  # the difference is inconsequential.  However, when this code is used for an
  # initial load of a long repo history it could of course be quite different.
  #
  # TODO: decide whether it matters.  Since commits have timestamps it seems we
  # could eliminate the long discrepancy with enough effort/complexity.
  def _ResolveRef(self, url, ref):
    if ref.startswith('origin/'):
      ref = ref[7:]

    key = (url, ref)
    if key in self._known_refs:
      # TODO: consider exposing some sort of control to the caller as to the
      # use/lifetime of this cache.  As used by gsubmodd, it saves a lot of time
      # during initial loading; but if used on a long-running service it means
      # we could miss updates.
      return self._known_refs[key]
    output = self._repo.run('ls-remote', '--exit-code', url, ref).split()
    assert output
    sha1 = output[0]
    assert SHA1_RE.match(sha1)
    self._known_refs[key] = sha1
    return sha1


  def WriteGitmodules(self):
    results = collections.OrderedDict()
    modules_config = []

    for submods in self._deps_list:
      for name, data in sorted(submods.iteritems()):
        url = data.url
        sha1 = data.sha1
        if not url:
          continue

        if not sha1:
          sha1 = 'master'

        if not SHA1_RE.match(sha1):
          sha1 = self._ResolveRef(url, sha1)
          assert sha1

        modules_config.extend([
            '[submodule "%s"]' % name,
            '\tpath = %s' % name,
            '\turl = %s' % url])

        results.pop(name, None)
        results[name] = sha1

    # Using modules_config as content, do the equivalent of writing it
    # to .gitmodules file, followed by `git add .gitmodules`.
    #
    gitmodules = '\n'.join(modules_config) + '\n'
    hsh = self._repo.run('hash-object', '-w', '--stdin', indata=gitmodules)
    self._repo.run('update-index',
                   '--add', '--cacheinfo', '100644', hsh, '.gitmodules')

    return results


  def UpdateSubmodules(self):
    """Writes a current version of .gitmodules file, and updates gitlinks.

    Relies on previously evaluated DEPS file content.
    """
    assert self._deps_list, ('Attempted UpdateSubmodules '
                             'without having called Evaluate()')
    submodules = self.WriteGitmodules()
    for path, sha1 in submodules.iteritems():
      self._repo.run('update-index',
                     '--add', '--cacheinfo', '160000', sha1, path)
