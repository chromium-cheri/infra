# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Compute best order for submission of CLs."""


import collections
import itertools


def optimize(cls):
  """Returns CLs in the order approximately minimizing the number of broken
  soft (CQ-Depend) dependencies.

  The hard_requirement dependencies for the same repo will be observed,
  assuming they don't form a cycle, which they shouldn't given that those follow
  Git's child->parent relationship, so must form a DAG.

  In case of a dependency cycle, breaks cycle arbitrarily but deterministically.
  """
  # Overall, this is as hard as a minimum feedback arc set, which is NP-Hard:
  # https://en.wikipedia.org/wiki/Feedback_arc_set#Minimum_feedback_arc_set
  # However, given intended use case, approximation is fine so long as
  # hard_requirement are obeyed.
  ordered, _ = _optimize(cls)
  return ordered


def _optimize(cls):
  # This is dfs-based toposort which backtracks if cycle is found and deletes
  # the latest followed edge with 'hard_requirement'=False (ie CQ-Depend edge).

  # Denoting V = len(cls), E = number of dependencies edges (bounded by O(V^2)),
  # the runtime is bounded by O(V*E), which worst case can be O(V**3).
  # In CQ's practice, E is usually O(V), so this is fine.
  #
  # This can be reduced to O(max(E, V)) by first computing isomorphic
  # graph of connected components via .hard_requirement=True edges and then
  # running toposorts on a graph of components AND inside each component
  # separately.
  # Alternative idea for improvement is to could accumulate a skiplist style
  # datastructure during iteration too, i.e. from node X what is the next
  # guaranteed-reachable node Y. Then during backtracking, just skip forward
  # over chains of hard_requirement changes. Also, with a reciprocal structure,
  # during 'skip back' phase one can skip directly to the nearest soft edge.

  result = []
  remaining_nodes = {_key(cl): cl for cl in cls}
  removed_edges = set()
  cycle_detector = set()

  def visit(k):
    """Returns whether cycle was detected and not yet resolved."""
    if k not in remaining_nodes:
      return False
    if k in cycle_detector:
      return True
    cycle_detector.add(k)
    cl = remaining_nodes[k]
    for dep in _remaining_deps(cl, remaining_nodes, removed_edges):
      while visit(_key(dep)):
        # Going deeper forms a cycle which can't be broken up at deeper levels.
        if dep.hard_requirement:
          # Can't break it at this level either, backtrack.
          cycle_detector.remove(k)
          return True
        # Greedily break cycle by removing this edge. This is why algo is
        # only an approximation.
        removed_edges.add((k, _key(dep)))
        break
    cycle_detector.remove(k)
    remaining_nodes.pop(k)
    result.append(cl)

  for cl in sorted(cls, key=_key):
    is_cycle = visit(_key(cl))
    if is_cycle:
      # A cycle was formed via .hard_requirement deps, which should not happen.
      # TODO(tandrii): log & alert with all the details for later debugging.
      raise ValueError('cycle found starting with %s' % cl)
  assert len(result) == len(cls)
  return result, len(removed_edges)


def _remaining_deps(cl, remaining_nodes, removed_edges):
  for d in cl.dependencies:
    if _key(d) not in remaining_nodes:
      continue
    if (_key(cl), _key(d)) in removed_edges:
      continue
    yield d

def _key(cl_or_dep):
  return (cl_or_dep.hostname, cl_or_dep.number)
