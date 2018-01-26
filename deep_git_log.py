# Presumed to be persistent, like data store.
ds_waited_by = {}   # rev -> set(rev). Must be transactional.
ds_waiting_on = {}  # rev -> set(rev). Must be transactional.
audited = set()

def audit(commit):
  assert all(parent in audited for parent in commit.parents)
  # TODO actual auditing work.IT MUST BE IDEMPOTENT.
  audited.add(commit)

def logRPC(rev, cursor=None):
  # gitiles.Log rpc.
  return Page(
      commits=[youngest descendant, ..., oldest ansestor],
      next_cursor=...)

DONE = True
POSTPONED = False

def audit_ancestors(rev):
  # THIS IS MAIN FUNCTION. IT MUST BE IDEMPOTENT.
  if rev in audited:
    return DONE
  page = logRPC(rev)
  assert page.commits[0] == rev

  with db.transaction():
    for i, c in enumerate(page.commits):
      if ((len(c.parents) > 1) or       # Merge commit with 2+ parents.
          (i +1 == len(page.commits)))  # Last commit in page.
        if audit_parents_recurse(c.parents, rev) != DONE:
          return POSTPONED
        page.commits = page.commits[:i+1]
        break
      elif i > 0 and c in ds_waiting_on:
        # Avoid doing the same work twice. Not nessary for correctness, but
        # useful optimazation for initial auditing of some large repo.
        ds_waiting_on.setdefault(rev, set()).add(c)
        ds_waited_by.setdefault(c, set()).add(rev)
        return POSTPONED

  for commit in reversed(page.commits):
    assert all(parent in audited for parent in commit.parents)
    if commit not in audited:
      audit(commit)
  return DONE


def audit_parents_recurse(parents, needed_for_rev):
  parents = [parent in parents if parent not in audited]
  if not parents:
    # All audited already, or we reached commit with no parents.
    return DONE
  # Assume we are on AppEngine.
  # We have to transform recursive calls to task queue tasks,
  # but after all parents are done, we have to make sure we come back to redo
  # `needed_for_rev`.
  ds_waiting_on[needed_for_rev] = set(parents)
  for parent in parents:
    ds_waited_by.setdefault(parent, set()).add(needed_for_rev)
    task_queue.put(parent)  # Processed by audit_later.
  return POSTPONED


def audit_later(rev):
  if audit_ancestors(rev) == POSTPONED:
    return POSTPONED
  with db.transaction():
    for needed_for_rev in ds_waited_by.pop(rev):
      ds_waiting_on[needed_for_rev].remove(rev)
      if not ds_waiting_on[needed_for_rev]:
        ds_waiting_on.pop(needed_for_rev)
        task_queue.put(needed_for_rev)  # Processed by audit_later.
