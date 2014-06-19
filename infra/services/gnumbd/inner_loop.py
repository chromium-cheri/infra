# Copyright 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Bundy: Adds metadata to git commits as they land in a primary repo.
(See also: Bundy Clock)

This is a simple daemon which takes commits pushed to a pending ref, alters
their message with metadata, and then pushes the altered commits to a parallel
ref.
"""

import collections
import logging
import re
import sys
import time

LOGGER = logging.getLogger('inner_loop')

from .support import git, data

from .support.util import thaw


DEFAULT_CONFIG_REF = 'refs/pending-config/main'
DEFAULT_REPO_DIR = 'gnumbd_repos'
FOOTER_PREFIX = 'Cr-'
COMMIT_POSITION = FOOTER_PREFIX + 'Commit-Position'
# takes a Ref and a number
FMT_COMMIT_POSITION = '{.ref}@{{#{:d}}}'.format
BRANCHED_FROM = FOOTER_PREFIX + 'Branched-From'


################################################################################
# Exceptions
################################################################################
class MalformedPositionFooter(Exception):
  def __init__(self, commit, header, value):
    super(MalformedPositionFooter, self).__init__(
        'in {!r}: "{}: {}"'.format(commit, header, value))


class NoPositionData(Exception):
  def __init__(self, commit):
    super(NoPositionData, self).__init__(
        'No {!r} or git-svn-id found for {!r}'.format(COMMIT_POSITION, commit))


################################################################################
# Commit Manipulation
################################################################################
def content_for(commit):
  """Calculates the comparable content for |commit|. Returns the content as a
  data.CommitData object.

  This strips out:
    * The parent(s)
    * The committer date
    * footers beginning with 'Cr-'
    * the 'git-svn-id' footer.

  Stores a cached copy of the result data on the |commit| instance itself.
  """
  if commit is None:
    return git.INVALID

  if not hasattr(commit, '_cr_content'):
    d = commit.data
    footers = thaw(d.footers)
    footers['git-svn-id'] = None
    for k in footers.keys():
      if k.startswith(FOOTER_PREFIX):
        footers[k] = None
    commit._cr_content = d.alter(
        parents=(),
        committer=d.committer.alter(timestamp=data.NULL_TIMESTAMP),
        footers=footers)
  return commit._cr_content  # pylint: disable=W0212


def get_position(commit, _position_re=re.compile('^(.*)@{#(\d*)}$')):
  """Returns (ref, position number) for the given |commit|.

  Looks for the Cr-Commit-Position footer. If that's unavailable, it falls back
  to the git-svn-id footer, passing back ref as None.

  May raise the MalformedPositionFooter or NoPositionData exceptions.
  """
  f = commit.data.footers
  current_pos = f.get(COMMIT_POSITION)
  if current_pos:
    assert len(current_pos) == 1
    current_pos = current_pos[0]

    m = _position_re.match(current_pos)
    if not m:
      raise MalformedPositionFooter(commit, COMMIT_POSITION, current_pos)
    parent_ref = git.Ref(commit.repo, m.group(1))
    parent_num = int(m.group(2))
  else:
    # TODO(iannucci): Remove this and rely on a manual initial commit?
    svn_pos = f.get('git-svn-id')
    if not svn_pos:
      raise NoPositionData(commit)

    assert len(svn_pos) == 1
    svn_pos = svn_pos[0]
    parent_ref = None
    try:
      parent_num = int(svn_pos.split()[0].split('@')[1])
    except (IndexError, ValueError):
      raise MalformedPositionFooter(commit, 'git-svn-id', svn_pos)

  return parent_ref, parent_num


def synthesize_commit(commit, new_parent, ref, clock=time):
  """Synthesizes a new Commit given |new_parent| and ref.

  The new commit will contain a Cr-Commit-Position footer, and possibly
  Cr-Branched-From footers (if commit is on a branch).

  The new commit's committer date will also be updated to 'time.time()', or
  the parent's date + 1, whichever is higher. This means that within a branch,
  commit timestamps will always increase (at least from the point where this
  daemon went into service).
  """
  # TODO(iannucci): See if there are any other footers we want to carry over
  # between new_parent and commit
  footers = collections.OrderedDict()
  parent_ref, parent_num = get_position(new_parent)
  # if parent_ref wasn't encoded, assume that the parent is on the same ref.
  if parent_ref is None:
    parent_ref = ref

  if parent_ref != ref:
    footers[COMMIT_POSITION] = [FMT_COMMIT_POSITION(ref, 1)]
    footers[BRANCHED_FROM] = [
        '%s-%s' % (new_parent.hsh, FMT_COMMIT_POSITION(parent_ref, parent_num))
    ] + list(new_parent.data.footers.get(BRANCHED_FROM, []))
  else:
    footers[COMMIT_POSITION] = [FMT_COMMIT_POSITION(ref, parent_num + 1)]
    footers[BRANCHED_FROM] = new_parent.data.footers.get(BRANCHED_FROM, ())

  # TODO(iannucci): We could be more order-preserving of user supplied footers
  # but I'm inclined not to care. This loop will be enough to keep stuff from
  # Gerrit-landed commits.
  for key, value in commit.data.footers.iteritems():
    if key.startswith(FOOTER_PREFIX) or key == 'git-svn-id':
      LOGGER.warn('Dropping key on user commit %s: %r -> %r',
                  commit.hsh, key, value)
      footers[key] = None

  # Ensure that every commit has a time which is at least 1 second after its
  # parent, and reset the tz to UTC.
  parent_time = new_parent.data.committer.timestamp.secs

  return commit.alter(
      parents=[] if new_parent is git.INVALID else [new_parent.hsh],
      committer=commit.data.committer.alter(
          timestamp=data.NULL_TIMESTAMP.alter(
              secs=max(int(clock.time()), parent_time + 1))),
      footers=footers,
  )


################################################################################
# Core functionality
################################################################################
def process_ref(real_ref, pending_tag, pending_tip, clock=time):
  """Given a |real_ref|, and the |pending_tag|..|pending_tip|, move any
  outstanding commits from |pending_tag| to |real_ref|, adding
  Cr-Commit-Position, etc. as appropriate.
  """
  # TODO(iannucci): use push --force-with-lease to reset pending to the real
  # ref?
  # TODO(iannucci): The ACL rejection message for the real ref should point
  # users to the pending ref.
  i = 0
  new_commits = list(pending_tag.to(pending_tip))
  if not new_commits:
    LOGGER.error('%r doesn\'t match %r, but there are no new_commits?',
                 pending_tag.ref, pending_tip.ref)
    return

  for commit in new_commits:
    parent = commit.parent
    if parent is git.INVALID:
      LOGGER.error('Cannot process pending merge commits %r', commit)
      return

    if content_for(parent) == content_for(real_ref.commit):
      break

    LOGGER.warn('Skipping already-processed commit on real_ref %r: %r',
                real_ref, commit.hsh)
    i += 1

  if i > 0:
    logging.warn('Catching up pending_tag %r (was %d behind)', pending_tag, i)
    new_tag_val = new_commits[i-1]
    if content_for(new_tag_val) != content_for(real_ref.commit):
      LOGGER.error('Content of new tag %r does not match content of %r!',
                   new_tag_val.hsh, real_ref.commit.hsh)
      return
    new_commits = new_commits[i:]
    pending_tag.fast_forward(new_tag_val)

  if not new_commits:
    LOGGER.warn('Tag was lagging for %r by %d, but no new commits are pending',
                real_ref, len(new_commits))
    return

  real_parent = real_ref.commit
  for commit in new_commits:
    assert content_for(commit.parent) == content_for(real_parent)
    synth_commit = synthesize_commit(commit, real_parent, real_ref, clock)

    # TODO(iannucci):  do multi-ref atomic push here.
    logging.info('Pushing synthesized commit %r for %r', synth_commit.hsh,
                 commit.hsh)
    real_ref.fast_forward(synth_commit)

    logging.debug('Pushing pending_tag %r', pending_tag)
    pending_tag.fast_forward(commit)
    real_parent = synth_commit


def punch_in(repo, cref, clock=time):
  """Execute a single pass over a fetched Repo.

  Will call |process_ref| for every branch indicated by the enabled_refglobs
  config option.
  """
  pending_tag_prefix = cref['pending_tag_prefix']
  pending_ref_prefix = cref['pending_ref_prefix']
  enabled_refglobs = cref['enabled_refglobs']

  def join(prefix, ref):
    return git.Ref(repo, '/'.join((prefix, ref.ref[len('refs/'):])))

  for refglob in enabled_refglobs:
    glob = join(pending_ref_prefix, git.Ref(repo, refglob))
    for pending_tip in repo.refglob(glob.ref):
      # TODO(iannucci): each real_ref could have its own thread.
      try:
        real_ref = git.Ref(repo, pending_tip.ref.replace(
            pending_ref_prefix, 'refs'))

        if real_ref.commit is git.INVALID:
          LOGGER.error('Missing real ref %r', real_ref)
          continue

        LOGGER.info('Processing %r', real_ref)
        pending_tag = join(pending_tag_prefix, real_ref)

        if pending_tag.commit is git.INVALID:
          LOGGER.error('Missing pending tag %r for %r', pending_tag, real_ref)
          continue

        if pending_tag.commit != pending_tip.commit:
          process_ref(real_ref, pending_tag, pending_tip, clock)
        else:
          if content_for(pending_tag.commit) != content_for(real_ref.commit):
            LOGGER.error('%r and %r match, but %r\'s content doesn\'t match!',
                         pending_tag, pending_tip, real_ref)
          else:
            LOGGER.info('%r is up to date', real_ref)
      except (NoPositionData, MalformedPositionFooter) as e:
        LOGGER.error('%s %s', e.__class__.__name__, e)
      except Exception:  # pragma: no cover
        LOGGER.exception('Uncaught exception while processing %r', real_ref)


def inner_loop(loop_count, repo, cref, clock=time):
  try:
    start = time.time()
    LOGGER.debug('Begin loop %d', loop_count)

    LOGGER.debug('fetching %r', repo)
    repo.run('fetch', stdout=sys.stdout, stderr=sys.stderr)
    cref.evaluate()
    punch_in(repo, cref, clock)

    LOGGER.debug('End loop %d (%f sec)', loop_count, time.time() - start)
  finally:
    try:
      # TODO(iannucci): This timeout should be an exponential backon/off.
      #   Whenever we push, we should decrease the interval at 'backon_rate'
      #   until we hit 'min_interval'.
      #   Whenever we fail/NOP, we should back off at 'backoff_rate' until we
      #   hit 'max_interval'.
      #
      #   When all is going well, this should be looping at < 1 sec. If things
      #   start going sideways, we should automatically back off.
      time.sleep(cref['interval'])
    except Exception:  # pragma: no cover
      LOGGER.exception('Uncaught exception in main loop (sleeping)')

