# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""cqdepend recursively finds dependencies of a Gerrit CL (change).

Dependencies can be expressed in two ways:

  * built-in Gerrit CL stacks, essentially following descendant-of relationships
    of Git commits corresponding to each CL. A CL stack always targets a single
    ref of a single repo.

    A Gerrit CL stack is the same as the section of a Gerrit page under the
    'Relation chain' section.

    For example, given a chain of 4 CLs, one of which (A) being already merged:

       ... -> base -> ... -> A' -> ref's tip.
                \
                 CL=A  (already merged as see A' above)
                   \
                    CL=B
                     \
                      CL=C
                        \
                         CL=D

    the dependencies of CL are:
      A: none, because A has already been merged.
         It is not clear which CLs Gerrit would even return if asked for related
         ones. This isn't a problem if CLs are landed in-order (as opposed to
         cherry-picking them out-of-order).
      B: A
      C: B, A.
      D: C, B, A.


  * flexible "CQ-Depend:" directives in footers of CL footers, which can chain
    CLs from arbitrary repositories even from different Gerrit hosts.

    CQ-Depend directives are special footers lines in CL descriptions.
    Footers are roughly "Key: arbitrary value" lines in the last paragraph of CL
    description, see more
    https://commondatastorage.googleapis.com/chrome-infra-docs/flat/depot_tools/docs/html/git-footers.html
    CQ-Depend directives are followed even if CL is merged. This is important
    in case some CLs in a dependency chain weren't submitted yet.

    CQ-Depend footer starts with "CQ-Depend:" prefix and contains comma
    separated values:

        CQ-Depend: VALUE[,VALUE]*

    where each VALUE is:

        [SUBDOMAIN:]NUMBER

    where if SUBDOMAIN is specified, it is a subdomain w/o "-review" suffix of a
    Gerrit host, e.g., just "chrome-internal" for
    https://chrome-internal-review.googlesource.com Gerrit host.

    for example, if a CL on chromium-review.googlesource.com has the following
    description:

        Example CL with explicit dependencies.

        This: is footer, because it is in the last paragraph.
          It may have non "key: value" lines,
          the next line says CL depends on chromium-review.googlesource.com/123.
        CQ-Depend: 123
          and multiple CQ-Depend lines are allowed, such as next line saying
          this CL also depends on pdfium-review.googlesource.com/987.
        CQ-Depend: pdfium:987
          Prefix is just "pdfium" and "-review" is implicitly inferred.
          For practicality, the following is not valid:
        CQ-Depend: pdfium-review:456
          It's OK to specify multiple comma separated CQ-Depend values:
        CQ-Depend: 123,pdfium:987

    On error handling:

     * valid CQ-Depend lines are ignored entirely if not in the last paragraph
       of CL's description (because they aren't Git/Gerrit footers).
       For example, in this description CQ-Depend is ignored:

          Title

          CQ-Depend: valid:123
          But this isn't last paragraph.

          Change-Id: Ideadbeef
          This-is: the last paragraph.

     * each CQ-Depend line is parsed independently from another,
       any invalid ones are silently ignored. For example,
          CQ-Depend: not valid, and so it is ignored.
          CQ-Depend: valid:123

     * In a single CQ-Depend line, each value is processed independently,
       and invalid values are ignored. For example:
          CQ-Depend: x:123, bad, 456
       will result in just 2 dependencies: "x:123" and "456".

Caveats:
  * dependencies are computed based on the latest patchset
    (aka current_revision) of each CL.
  * since Gerrit doesn't support atomic reads across several changes,
    neither does this library guarantee that returned results are consistent
    (ie no guarantee that at some point in time, each CL in returned result had
    specific latest revision and dependencies as are returned).
"""

import collections
import datetime
import itertools
import logging
import re

import attr

from . import git_footers


def parse_cq_depend(cl):
  """Parses CL's description footers and returns list of referenced CLs.

  Invalid values are silently ignored, see module doc above for more info.
  """
  assert cl and cl.description and cl.host, (cl, cl.description, cl.host)
  # Host must look like "xxx-review.do.ma.in".
  dot = cl.host.find('.')
  assert cl.host[:dot].endswith('-review')
  common_host_suffix = cl.host[dot - len('-review'):]
  deps = set()
  # Normalized footer key is capitalized first letter of each word, separated by
  # dashes, hence Cq-Depend.
  for vs in git_footers.parse_footers(cl.description).get('Cq-Depend', []):
    for v in vs.split(','):
      try:
        subdomain, number = _parse_cq_depend_value(v)
      except ValueError:
        continue  # ignore malformed footers.
      host = subdomain + common_host_suffix if subdomain else cl.host
      deps.add(CL(host=host, number=number))
  return sorted(deps)


@attr.s(frozen=True, cmp=True, slots=True)
class LintMessage(object):
  lineno = attr.ib(type=int)
  badtext = attr.ib(type=str)
  level = attr.ib(type=str)  # "WARNING" or "ERROR"
  message = attr.ib(type=str)


def lint_cq_depend(description):
  """Lints CL description for syntactically incorrect usages of Cq-Depend.

  Returns list of LintMessage.
  """
  messages = []
  # Can't use parsed footers because that list omits malformed footer lines,
  # but this code wants to keep track of line numbers,
  # such that eventually it can be used in Tricium.
  not_footers, footers, _parsed_footers = git_footers.split_footers(description)
  for i, l in enumerate(not_footers):
    kv = git_footers.parse_footer(l)
    if kv is None:
      continue
    if git_footers.normalize_name(kv[0]) == 'Cq-Depend':
      messages.append(LintMessage(
          lineno=i+1,
          badtext=l,
          level='WARNING',
          message='CQ-Depend must be in the last paragraph (like Change-Id:)'))

  for i, l in enumerate(footers):
    kv = git_footers.parse_footer(l)
    if kv is None:
      continue
    if git_footers.normalize_name(kv[0]) != 'Cq-Depend':
      continue
    for v in kv[1].split(','):
      try:
        _parse_cq_depend_value(v)
      except ValueError as err:
        messages.append(LintMessage(
            lineno=i+1+len(not_footers),
            badtext=v,
            level='ERROR',
            message='CQ-Depend directive malformed: %s' % err))
  return messages


def compute_dependencies(root_cl, gerrit_accessor):
  """Computes dependencies of a given CL.

  Args:
    root_cl (CL): at least host and number must be set. All other fields are
      ignored by this function but will be available to
      `GerritAccessor.get_change_details` implementation to decide if
      CL is `OUTOFSCOPE` before actually querying Gerrit.
    gerrit_accessor (GerritAccessor): used to query Gerrit.
      No retries are done by this function, all errors are propagated as is.

  Returns:
    CL instance corresponding to root_cl with .deps fields populated with its
      dependencies, each also a CL instance, and so on recursively.
  """
  resolved = {}
  def resolve_deps(cl):
    key = (cl.host, cl.number)
    r = resolved.get(key)
    if r:
      return r

    details = gerrit_accessor.get_change_details(cl)
    if details is GerritAccessor.OUTOFSCOPE:
      cl = attr.evolve(cl, outofscope=True, deps=None)
      resolved[key] = cl
      return cl
    cl = _cl_from_change_info(cl.host, details)
    # The following assert is primarily for tests to ensure mocked response
    # gives details of the CL as requested.
    assert (cl.host, cl.number) == key, 'wrong detailed CL returned: %s' % cl
    resolved[key] = cl
    deps = set(resolve_deps(dep) for dep in parse_cq_depend(cl))
    if cl.status != 'MERGED':
      git_all, git_just_parents = _get_git_based_deps(cl, gerrit_accessor)
      deps.update(resolve_deps(dep) for dep in git_all)
      cl.must_submit_after.extend(resolve_deps(dep) for dep in git_just_parents)
    cl.deps.extend(sorted(deps))
    return cl
  return resolve_deps(root_cl)


class GerritAccessor(object):
  """Abstracts out necessary Gerrit RPCs for `compute_dependencies`."""

  # Special value to return from get_change_details if cl is out of scope.
  OUTOFSCOPE = object()

  def get_change_details(self, cl):
    """Executes Gerrit API call GET /changes/<number>/detail with options set to
    at least ALL_REVISIONS and CURRENT_COMMIT.

    Doc:
      https://gerrit-review.googlesource.com/Documentation/rest-api-changes.html#get-change-detail

    Returns:
      (dict|OUTOFSCOPE) if `cl` is in scope, returns dict representing Change
        details from Gerrit JSON response.
        Otherwise, must be special `OUTOFSCOPE` value, in which case:
          * currently queried CL's dependencies won't be explored,
          * but CL will still be returned in the resulting graph,
          * CL's `outofscope` will be set to True and `deps` set to None.
    Raises:
      all exceptions are propagated through `compute_dependencies`.
    """
    raise NotImplementedError()

  def get_related(self, cl):
    """Executes Gerrit API call GET /changes/<number>/revisions/<rev>/related.

    Doc:
      https://gerrit-review.googlesource.com/Documentation/rest-api-changes.html#get-related-changes

    Returns:
      (dict) representing related changes from Gerrit JSON response.
    Raises:
      all exceptions are propagated through `compute_dependencies`.
    """
    raise NotImplementedError()


@attr.s(frozen=True, cmp=True, slots=True)
class CL(object):
  host = attr.ib(type=str)
  number = attr.ib(type=int)

  # If True, indicates that this CL's deps weren't resolved,
  # because CL is out of scope.
  outofscope = attr.ib(type=bool, default=False)

  # Numeric patchset corresponding to .revision.
  patchset = attr.ib(type=int, default=None)

  # Gerrit project, aka repo name, e.g., "v8/v8", "chromium/src".
  project = attr.ib(type=str, default=None)
  # Target Git ref, e.g., "refs/heads/master".
  target_ref = attr.ib(type=str, default=None)
  # Latest (aka current) revision at the time of querying Gerrit.
  revision = attr.ib(type=str, default=None)
  # Description (aka commit message) corresponding to .revision.
  description = attr.ib(type=str, default=None)
  # Gerrit Status: NEW, MERGED, ABANDONED.
  status = attr.ib(type=str, default=None)
  # Immediate deps. Use .flatten_deps() if you want all of them.
  deps = attr.ib(type=list, factory=list, hash=False)
  # Subset of deps which must be submitted before this CL.
  # These are derived from Git child->parent(s) relationship
  # and include only CLs corresponding to immediate parents of this CL.
  #
  # Typically, it'd contain at most 1 element. For example, for CL C below
  #
  #     (merged base) <- A <- B <- C
  #
  # must_submit_after would contain [B].
  #
  # However, there may be more if C has >1 parent. For example:
  #
  #                    /-> A  -\
  #     (merged base) -         -> C
  #                    \-> B  -/
  #
  # in which case must_submit_after will be [A, B].
  must_submit_after = attr.ib(type=list, factory=list, hash=False)

  def flatten_transitive_deps(self):
    """Returns all transitive dependencies excluding this CL in case of cycles.

    Answers: which CLs must be submitted before or at the same time as this CL?

    Must be called on a CL with computed deps, such as the one returned by
    `compute_dependencies()`.

    Returns:
      list of CLs.
    """
    flat = []
    visited = set()
    def dfs(cl):
      if cl in visited:
        return
      visited.add(cl)
      flat.append(cl)
      if not cl.outofscope:
        for d in cl.deps:
          dfs(d)

    dfs(self)
    assert flat[0] is self
    return flat[1:]


# Internal helpers.

_cq_depend_value_regexp = re.compile(r'^\s*(\w[-\w]*:)?(\d+)\s*$')


def _parse_cq_depend_value(value):
  m = _cq_depend_value_regexp.match(value)
  if not m:
    raise ValueError('`CQ-Depend: %s`: invalid format' % value)
  subdomain, number = m.groups()
  number = int(number)
  if subdomain:
    subdomain = subdomain[:-1].lower() # subdomain in regexp ends with ":".
    if subdomain.endswith('-review'):
      raise ValueError('`CQ-Depend: %s`: must not include -review' % value)
  return subdomain, number


def _cl_from_change_info(host, ci):
  rev = ci['current_revision']
  rev_info = ci['revisions'][rev]
  target_ref = ci['branch']
  if not target_ref.startswith('refs/'):
    target_ref = 'refs/heads/' + target_ref
  return CL(
      host=host,
      number=int(ci['_number']),
      patchset=int(rev_info['_number']),
      revision=rev,
      project=ci['project'],
      target_ref=target_ref,
      description=rev_info['commit']['message'],
      status=ci['status'])


@attr.s(frozen=True, cmp=True, slots=True)
class _Related(object):
  number = attr.ib(type=int)
  revision = attr.ib(type=str)
  parents = attr.ib(type=tuple)
  # FYI attributes; not used by `_get_git_based_deps`, but recorded for
  # later use by `GerritAccessor.get_change_details` implementation to decide
  # if CL is `OUTOFSCOPE` before actually querying Gerrit.
  project = attr.ib(type=str)
  status = attr.ib(type=str)

  @classmethod
  def from_related_info(cls, ri):
    return cls(
        number=ri['_change_number'],
        revision=ri['commit']['commit'],
        parents=tuple((p['commit'] for p in ri['commit']['parents'])),
        project=ri['project'],
        status=ri['status'])


def _get_git_based_deps(cl, gerrit_accessor):
  """Computes dependencies of this CL following Git's child->parent graph.

  Gerrit CL is a commit, which may have 0+ parents, some of which correspond
  to CLs, and so on recursively. Typically, CLs have exactly one parent,
  forming a chain, but >1 parents are possible and maybe even 0-parents (first
  CL on a branch).

  Returns _GitDeps:
    * deps (list[CL]): CLs which correspond to ancestors of the commit
      representing this CL in order of increasing distance from this commit
      counting child->parent edges, ties resolved using CL number for
      determinism.
    * immediate_parents (list[CL]): sublist of the above which contains
      just the CLs corresponding to the immediate parents of this CL.
      These CLs must be submitted before this CL, while the remaining `deps`
      may not have to be (e.g., if immediate parent CL received a new patchset
      with different parent).
  """
  assert cl.host and cl.number and cl.revision, cl
  # Gerrit does not provide API that returns just the changes which a given
  # change depends on, but has an API call that returns the following changes:
  #   (1) those on which this change depends, transitively. Among these,
  #       some CLs may have been already merged.
  #   (2) this change itself, with its commit and parent(s) hashes
  #   (3) changes which depend on this change transitively
  # We need (1).
  related = [_Related.from_related_info(related_info)
             for related_info in gerrit_accessor.get_related(cl)['changes']]
  if not related:
    # Gerrit may not bother to return the CL itself if there are no related
    # changes.
    return [], []

  # Sanity check for better error message if Gerrit API changes
  these_changes = [r for r in related if r.number == cl.number]
  if len(these_changes) != 1:
    logging.error('Gerrit related changes should have exactly 1 change '
                  'matching the given one %s, got %s, all related %s',
                  cl, these_changes, related)
    raise Exception('Unexpected Gerrit get_related response')
  this_change = these_changes[0]

  # Construct a map from revision to a list of changes that it represents.
  # One may think that list is not necessary:
  #   two CLs with the same revision should (% sha1 collission) have equal
  #   commit messages, and hence Change-Id, so should be really the same CL.
  # However, many Gerrit projects do not require Change-Id in commit message at
  # upload time, instead generating new Change-Id on the fly.
  revision_to_changes = {}
  for r in related:
    revision_to_changes.setdefault(r.revision, []).append(r)

  immediate_parents_count = sum(len(revision_to_changes.get(parent_hash, []))
                                for parent_hash in this_change.parents)

  # Now starting from this_change and following parents relation,
  # find all issues that we can reach via breadth first traversal ordeded by
  # distance from this CL.
  # Note that diamond-shaped child->[parent1, parent2]->grantchild are
  # possible, so keeping track of visited commits is required. Furthermore,
  # the same CL number may appear multiple times in the chain under different
  # revisions (patchets).
  visited_revs = {this_change.revision}
  ordered = []
  next_level = [this_change]
  while next_level:
    cur_level, next_level = next_level, []
    ordered.extend(sorted(cur_level, key=lambda r: r.number))
    for r in cur_level:
      for parent_hash in r.parents:
        for pr in revision_to_changes.get(parent_hash, []):
          if pr.revision in visited_revs:
            continue
          visited_revs.add(pr.revision)
          next_level.append(pr)

  # immediate_parents_count of related records must follow this change
  # in the ordered list.
  assert len(ordered) >= immediate_parents_count + 1
  assert ordered[0].number == this_change.number

  # Specific revision doesn't matter, CQ always looks at latest revision,
  # but since the same CL may have >1 revision, the CL number may be added
  # several times into `ordered`.
  skip_deps_with_numbers = {this_change.number}
  deps, immediate_parents = [], []
  for i, o in enumerate(ordered):
    if o.number not in skip_deps_with_numbers:
      skip_deps_with_numbers.add(o.number)
      dep = CL(host=cl.host, number=o.number)
      deps.append(dep)
      if i < immediate_parents_count + 1:
        immediate_parents.append(dep)
  return deps, immediate_parents
