# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Implementation of PendingManager for Gerrit."""

import collections
import datetime
import itertools
import json
import logging

import attr
import requests.exceptions

from infra_libs import ts_mon
from infra_libs.time_functions import zulu as izulu

from infra_internal.services.cq import alerts
from infra_internal.services.cq import cros_migration
from infra_internal.services.cq import errors
from infra_internal.services.cq import gerrit_util
from infra_internal.services.cq import zulu
from infra_internal.services.cq.pb import cq_pb2
from infra_internal.services.cq.pending_manager import base
from infra_internal.services.cq.utils import attr_types
from infra_internal.services.cq.utils import decorators
from infra_internal.services.cq.verification import base as vbase


_BOT_DATA_PREFIX = 'Bot data: '

_CL_SUBMIT_TRIES = 5


def _make_bot_data(action, tstamp, revision, attempt_cls):
  data = {
    'action': action,
    'triggered_at': izulu.to_zulu_string(tstamp),
    'revision': revision,
  }
  if attempt_cls and len(attempt_cls) > 1:
    data['cls'] = ['%s:%d' % (cl.hostname, cl.number) for cl in attempt_cls]
  return _BOT_DATA_PREFIX + json.dumps(data)



def _parse_cq_message(message):
  """Returns (human_message, data) if parsable, otherwise None."""
  try:
    index = message.find(_BOT_DATA_PREFIX)
    if index == -1:
      return None
    data_start_index = index + len(_BOT_DATA_PREFIX)
    return message[:index].rstrip(), json.loads(message[data_start_index:])
  except:  # pylint: disable=bare-except
    return None


def _make_cq_self_canceled_message(
    human_message, tstamp, revision, attempt_cls):
  return '%s\n\n%s' % (
      human_message, _make_bot_data('cancel', tstamp, revision, attempt_cls))


def _parse_cq_self_canceled_message(message):
  """Return (triggered_at_timestamp, revision) or None if not cancel message."""
  try:
    res = _parse_cq_message(message)
    if res:
      _, data = res
      if data['action'] == 'cancel':
        tstamp = zulu.parse_stiptime(data['triggered_at'])
        revision = data['revision']
        if tstamp and revision:
          return tstamp, revision
  except Exception as e:
    logging.warn('failed to parse message %s: %s', message, e)
  return None


def _get_cq_self_canceled_tstamp(change_info):
  """Returns timestamp of previous attempt of CQ if it was canceled by CQ.
  If CQ never canceled current (number, revision) returns None.

  Note: this is **not** a timestamp of when cancelation happened, but of
  whatever _get_cq_triggered_info returned that triggered previous attempt.
  """
  def _parse_timestamps():
    for message_info in change_info.messages:
      res = _parse_cq_self_canceled_message(message_info.message)
      if res:
        tstamp, revision = res
        if change_info.current_revision == revision:
          yield tstamp

  tstamps = list(_parse_timestamps())
  return max(tstamps) if tstamps else None


def _parse_cq_started_message(message):
  """Returns (triggered_at_tstamp, revision) or None if not a start message."""
  try:
    res = _parse_cq_message(message)
    if res:
      _, data = res
      if data['action'] == 'start':
        tstamp = zulu.parse_stiptime(data['triggered_at'])
        revision = data['revision']
        if tstamp and revision:
          return tstamp, revision
  except Exception as e:
    logging.warn('failed to parse message %s: %s', message, e)
  return None


def _find_cq_started_message(change_info, tstamp, revision):
  """Returns message_info of a start message or None if not found."""
  for message_info in change_info.messages:
    res = _parse_cq_started_message(message_info.message)
    if res == (tstamp, revision):
      return message_info
  return None


def _reset_cq_votes(gerrit, cl):
  """Returns error or None on success."""
  assert isinstance(cl, GerritCL), type(cl)
  # Gerrit CL's Commit-Queue label can be voted by multiple users, setting
  # potentially conflicting scores, such as +1 and +2. CQ chooses one of the
  # votes as triggering a CQ attempt (see _get_cq_triggered_info for choice
  # logic). When the attempt finishes, we want to make re-triggering CQ easy.
  # Thus, we want to remove the triggering vote, but before doing that, we need
  # to remove other votes first, otherwise they would trigger CQ again during
  # the next CQ loop. Should we fail to remove any of these other votes, we
  # should keep the triggering vote, such that during next CQ loop, we'd retry
  # anyway.
  #
  # Why? Here is a motivating example timeline:
  #  - User A votes +2 (triggering vote). CQ starts full run.
  #  - User B votes +1 (missing that user A already voted +2). CQ ignores this
  #    vote and continues with previously started full run.
  #  - CQ attempt fails.
  #  - CQ tries to remove vote from user B, but fails. Note, that triggering
  #    vote from user A stays.
  #  - In the next loop, CQ successfully removes vote from user B and triggering
  #    vote from user A, and now the attempt is properly canceled.

  def unvote(on_behalf_of):
    _, err = gerrit.add_labels(cl.change_info,
                               labels={gerrit_util.CQ_LABEL: 0},
                               notify=gerrit_util.NotifyOptions.NONE,
                               on_behalf_of=on_behalf_of)
    return err

  triggered_by_account_id = cl.triggered_info.account_id
  error = None
  for vote in cl.change_info.labels[gerrit_util.CQ_LABEL].votes:
    if vote.value and vote.account_id != triggered_by_account_id:
      error = unvote(vote.account_id) or error
  if not error:
    error = unvote(triggered_by_account_id)
  return error


def _cancel_attempt_on_cl(gerrit, cl, message, attempt_cls):
  """Posts a message and cancels attempt on one of the attempt's CLs."""
  err = _reset_cq_votes(gerrit, cl)
  if err:
    logging.warn('Failed to unset Commit-Queue label on %s due to: %s', cl, err)
    message += ('\n\n'
          'The CQ failed to unset the Commit-Queue label on your behalf. '
          'Please unvote and revote on the Commit-Queue label to retry.')
    message = _make_cq_self_canceled_message(
        message, cl.triggered_info.timestamp, cl.change_info.current_revision,
        attempt_cls)
  else:
    # Since CQ votes were successfully removed, there is no need to add
    # _BOT_DATA_PREFIX and the rest of stuff to this message.
    pass

  _, err = cl.add_unique_comment_per_run(gerrit, message, send_email=True)
  if err:
    logging.warn('failed to cancel attempt on %s: %s', cl, err)


def _cancel_attempt(gerrit, attempt, message):
  """Posts a message on each CL of the attempt and cancels attempt."""
  # TODO(tandrii): propagate errors and ensure retry happens.
  # Currently, if interrupted, CQ would start looking at remaining CLs
  # as if they suddenly got CQed.
  for cl in attempt.cls:
    _cancel_attempt_on_cl(gerrit, cl, message, attempt.cls)


@attr.s(frozen=True)
class TriggeredInfo(object):
  timestamp = attr.ib(validator=attr.validators.instance_of(datetime.datetime))
  mode = attr.ib(validator=attr.validators.instance_of(gerrit_util.CQVote))
  account_id = attr.ib(validator=attr.validators.instance_of(int))
  # Sometimes email isn't set for a user.
  email = attr.ib(
      validator=attr.validators.instance_of((basestring, type(None))))


def _get_cq_triggered_info(change_info):
  """Returns TriggeredInfo of a CQ triggered on a CURRENT revision or None.

  Returns None if either:
    * CQ was never triggered
    * CQ was triggered and then canceled (either by a user or a CQ itself).
    * CQ was triggered, then new patchset was uploaded but CQ vote wasn't
      copied.
    * CQ was triggered, but canceled by CQ user on Gerrit.
  """
  cq_label_info = change_info.labels[gerrit_util.CQ_LABEL]
  if not cq_label_info:
    logging.warning('change %s doesn\'t have %s label',
                    change_info.number, gerrit_util.CQ_LABEL)
    return None
  # Check if there was a previous attempt that got canceled by means of a
  # comment. Normally, CQ would remove appropriate label, but in case of ACLs
  # misconfiguration preventing CQ from removing votes on behalf of users,
  # CQ will abort attempt by posting special comment.
  prev_attempt = _get_cq_self_canceled_tstamp(change_info)
  if prev_attempt is None:
    # Nobody should use CQ before 1970:
    #   if you can travel in time, write new CQ - it'll cost no time!
    prev_attempt = zulu.EPOCH

  # Filter out:
  #  * all unreasonable values that might be returned by Gerrit
  #  * those before previous CQ attempted was canceled, which may happen
  #    if someone misconfigures ACLs for CQ in Gerrit, preventing CQ from
  #    removing CQ votes.
  votes = [v for v in cq_label_info.votes
           if v.value and v.value > gerrit_util.CQVote.NOT_READY and
              v.date and v.date > prev_attempt]
  if not votes:
    return None

  # Select by the highest value vote first, disambgiguate by the earliest one.
  # Thus, the second CQ+2 vote won't result in a new CQ attempt.
  vote = max(votes, key=lambda v: (v.value, zulu.now() - v.date))

  if vote.value == gerrit_util.CQVote.DRY_RUN:
    mode = gerrit_util.CQVote.DRY_RUN
  else:
    mode = gerrit_util.CQVote.FULL_RUN
    if vote.value > gerrit_util.CQVote.FULL_RUN:
      logging.warn('change %s has too high value %s (max: %s) for %s label',
                   change_info.number, vote.value, gerrit_util.CQVote.FULL_RUN,
                   gerrit_util.CQ_LABEL)

  # Gerrit may copy CQ vote(s) to next patchset in some project configurations.
  # In such cases, CQ vote timestamp will be *before* new patchset creation,
  # and yet *this* CQ attempt started only when new patchset was created.
  # So, attempt start is the latest of timestamps (CQ vote, this patchset
  # creation).
  date = vote.date
  if date < change_info.current_revision_info.created:
    date = change_info.current_revision_info.created
  return TriggeredInfo(date, mode, vote.account_id, vote.email)


def _is_cq_triggered(change_info):
  """True if cq is triggered on CURRENT revision of a change."""
  return _get_cq_triggered_info(change_info) is not None


def _get_patchset_url(cl):
  return 'https://%s/c/%s/%s' % (cl.hostname, cl.number, cl.patchset)


def _is_patch_after_code_review(cl):
  """Returns True if the patch sent to CQ was uploaded after CR+1 was set."""
  uploaded = cl.change_info.current_revision_info.created
  labelinfo = cl.change_info.labels.get('Code-Review')
  if not labelinfo or len(labelinfo.votes) == 0:
    # Apparently the Code-Review label isn't set at all. This shouldn't happen.
    return True

  max_value = max([int(v) for v in labelinfo.possible_values])
  approved = False
  for vote in labelinfo.votes:
    if vote.value is None:
      # The user represented by this ApprovalInfo doesn't have permission to
      # vote on this label. But Gerrit returns an ApprovalInfo for them anyway
      # because they voted on some other label, and Gerrit is silly.
      continue
    if vote.email == cl.change_info.owner_email:
      # This approval is by the owner of the CL, so we don't care about it
      # at all.
      continue
    approved = True
    if int(vote.value) >= max_value and vote.date >= uploaded:
      # At least one full Code-Review approval was at or after the last upload.
      return False
  if not approved:
    # The CL was never approved at all (or only approved by the owner), so
    # technically the current patchset wasn't uploaded after approval.
    return False
  return True


def _unique_gerrit_attempt_key(cls):
  tuples = sorted(
      (cl.hostname, cl.number, cl.change_info.current_revision,
       cl.triggered_info.timestamp, cl.triggered_info.mode,
       cl.triggered_info.account_id)
      for cl in cls)
  return '\x00'.join(str(x) for x in itertools.chain.from_iterable(tuples))


class GerritCandidate(base.Candidate):
  """A Candidate change representing a Gerrit change with CQ+1 or +2 vote."""

  def __init__(self, cqed_changes):
    """Constructs a new 'GerritCandidate'.

    Args:
      change_info: (ChangeInfo) The Gerrit ChangeInfo.
          Must contain the information specified by the options specified in
          gerrit_util.gerrit.Gerrit.get_candidates():
              CURRENT_FILES, ALL_REVISIONS, DETAILED_LABELS,
              DETAILED_ACCOUNTS, MESSAGES, and COMMIT_FOOTERS.
          It must also be triggered.
      config_group: (cq_pb2.ConfigGroup) using which this Candidate is
          being considered.
    """
    assert all(isinstance(c, gerrit_util.CQedChange) for c in cqed_changes), [
        type(c) for c in cqed_changes]
    config_group = cqed_changes[0].config_group
    assert all(cqed.config_group is config_group for cqed in cqed_changes)
    super(GerritCandidate, self).__init__(
        cls=tuple(map(GerritCL.from_cqed, cqed_changes)),
        config_group=config_group)

  # Overrides 'Candidate.unique_attempt_key'
  @decorators.cached_property
  def unique_attempt_key(self):
    return _unique_gerrit_attempt_key(self.cls)


@attr.s(repr=False, frozen=True)
class GerritCL(base.CL):
  change_info = attr.ib(
      validator=attr.validators.instance_of(gerrit_util.ChangeInfo))
  triggered_info = attr.ib(validator=attr.validators.instance_of(TriggeredInfo))

  @classmethod
  def from_cqed(cls, cqed):
    triggered_info = _get_cq_triggered_info(cqed.change_info)
    assert triggered_info
    return cls(
        hostname=cqed.change_info.hostname,
        number=cqed.change_info.number,
        patchset=cqed.change_info.current_revision_info.patchset,
        earliest_equivalent_patchset=(
            cqed.change_info.earliest_equivalent_patchset),

        project=cqed.change_info.project,
        target_ref=cqed.change_info.target_ref,
        description=cqed.change_info.description,

        triggered_at=triggered_info.timestamp,
        dry_run=(triggered_info.mode == gerrit_util.CQVote.DRY_RUN),
        triggered_by=triggered_info.email,
        owner=cqed.change_info.owner_email,

        is_private=cqed.change_info.is_private,
        filenames=cqed.change_info.filenames,
        dependencies=cqed.dependencies,

        change_info=cqed.change_info,
        triggered_info=triggered_info,
    )

  def __repr__(self):
    return '%s/%s' % (self.hostname, self.number)

  def get_url(self):
    return 'https://%s/%s' % (self.hostname, self.number)

  @property
  def voted_cq_account_ids(self):
    """Generator of account_id of all those who voted on CQ label.

    Note that several people may vote on CQ label, but only one of those votes
    will be considered as triggering CQ, yet this method returns ids of all
    voters with the intention of notifying them.

    Originally, we notified based on emails, but it turns out emails aren't
    necessarily unique in Gerrit backends (https://crbug.com/787646,
    http://b/68946176), CQ now uses account_id which so far is unique.
    """
    for vote in self.change_info.labels[gerrit_util.CQ_LABEL].votes:
      if vote.value > 0:
        assert vote.account_id
        yield vote.account_id

  def add_comment(self, gerrit, message, send_email):
    notify = gerrit_util.NotifyOptions.NONE
    to = None
    if send_email:
      if not self.dry_run:
        notify = gerrit_util.NotifyOptions.OWNER_REVIEWERS
      else:
        to = sorted(set([self.change_info.owner_account_id] +
                        list(self.voted_cq_account_ids)))

    subtag = 'dry-run' if self.dry_run else 'full-run'
    # TODO(tandrii): perhaps categorize CQ messages using third part of the tag.
    tag = 'autogenerated:cq:%s' % subtag
    return gerrit.add_comment(
        self.change_info, message, notify=notify, tag=tag, to=to)

  # Overrides 'GerritCL.add_unique_comment_per_run'
  def add_unique_comment_per_run(self, gerrit, comment, send_email):
    # Fetch up-to-date messages from Gerrit.
    change_info, err = gerrit.get_change_details_ignore_cache(self.change_info)
    if err:
      return None, err

    for message_info in change_info.messages:
      if message_info.date < self.triggered_info.timestamp:
        continue
      if message_info.message.rstrip().endswith(comment.strip()):
        # Already posted.
        return None, None
    return self.add_comment(gerrit, comment, send_email)

  @property
  def repo_url(self):
    """URL of git repository."""
    # TODO(tandrii): delete legacy in https://crbug.com/925954.
    parts = self.hostname.split('.')
    assert parts[0].endswith('-review'), 'bad gerrit hostname?'
    parts[0] = parts[0][:-len('-review')]
    return 'https://%s/%s' % ('.'.join(parts), self.change_info.project)

  def get_patch_ref(self, patchset):
    """Git ref pointing to commit of the given patchset."""
    # TODO(tandrii): delete legacy in https://crbug.com/925954.
    assert isinstance(patchset, int), (type(patchset), patchset)
    for rev_info in self.change_info.revisions.itervalues():
      if rev_info.patchset == patchset:
        return rev_info.patch_ref
    assert False, 'Unknown patchset: %s' % patchset

  def get_try_job_properties(self, patchset):
    # TODO(tandrii): delete legacy in https://crbug.com/925954.
    return {
      'patch_storage': 'gerrit',
      'patch_gerrit_url': 'https://%s' % self.hostname,
      'patch_project': self.project,
      'patch_issue': self.number,
      'patch_set': patchset,
      'patch_repository_url': self.repo_url,
      'patch_ref': self.get_patch_ref(patchset),

      'revision': 'HEAD',
    }

  def get_try_job_buildset(self, patchset):
    return 'patch/gerrit/%s/%d/%d' % (self.hostname, self.number, patchset)

  def get_try_job_valid_patchsets(self):
    return range(
        self.change_info.earliest_equivalent_patchset, self.patchset + 1)


class GerritAttempt(base.Attempt):
  """A specialization of the 'Attempt' class for Gerrit."""

  def __init__(self, candidate):
    super(GerritAttempt, self).__init__(candidate.cls, candidate.config_group)

  # Overrides 'Attempt.unique_attempt_key'
  @decorators.cached_property
  def unique_attempt_key(self):
    return _unique_gerrit_attempt_key(self.cls)

  # Overrides 'Attempt.get_try_job_valid_patchsets'
  def get_try_job_valid_patchsets(self):
    return self.cls[0].get_try_job_valid_patchsets()

  # Overrides 'Attempt.get_try_job_changes'
  def get_try_job_changes(self):
    # TODO(tandrii): delete after buildbucket v2 migration.
    return [{
      'author': {'email': cl.change_info.owner_email},
      'repo_url': cl.repo_url,
    } for cl in self.cls_ordered_for_commit]


class GerritPendingManager(base.PendingManager):
  """A Gerrit implementation of the PendingManager class."""

  def __init__(self, config, rpc_clients, tryjob_cancelator):
    super(GerritPendingManager, self).__init__(
        config, rpc_clients, tryjob_cancelator)
    self._gerrit = rpc_clients.code_review

  # Overrides 'PendingManager._get_candidates'
  def _get_candidates(self):
    cqed, err = self._gerrit.get_candidates()
    if err:
      return [], err
    result = _triage_candidate_cls(cqed)
    logging.debug(
        'triage candidates: %d ignored, %d grouped, %d unstable %s',
        len(result.ignored),
        sum(map(len, result.grouped)), sum(map(len, result.unstable)),
        result.unstable)
    if result.cros_cq:
      # Each of these has LCQ+1 set, s.t. legacy CrOS CQ is responsible for
      # them. So, LUCI (this) CQ will ignore them until LCQ+1 is removed.
      logging.debug(
          '%d groups (%d CLs) fully delegated to CrOS',
          len(result.cros_cq), sum(map(len, result.cros_cq)))
    candidates = [GerritCandidate(group) for group in result.grouped]
    logging.debug('Computed %d candidates: %s', len(candidates), candidates)
    return candidates, None

  # Overrides 'PendingManager._start_verification'
  def _start_verification(self, candidate):
    assert isinstance(candidate, GerritCandidate), (candidate, type(candidate))
    # It's OK to re-use candidate because it's immutable.
    attempt = GerritAttempt(candidate)
    pickup_latencies = []
    errs = []
    for cl in attempt.cls:
      pickup_latency, err = self._post_started_message(cl, attempt)
      if err:
        errs.append(err)
      else:
        pickup_latencies.append(pickup_latency)
    return attempt, pickup_latencies, errs

  # Overrides 'PendingManager._on_cancel'
  def _on_cancel(self, attempt, message):
    _cancel_attempt(self._gerrit, attempt, message)

  # Overrides 'PendingManager._is_attempt_stale'
  def _is_attempt_stale(self, attempt):
    if super(GerritPendingManager, self)._is_attempt_stale(attempt):
      return True
    for cl in attempt.cls:
      current_details, err = self._gerrit.get_change_details_cached(
          cl.change_info)
      if err:
        # If there was an error fetching the details, just assume the patchset
        # is not stale, and we'll check again on the next CQ loop.
        continue
      if current_details is None:
        # 404 aka Gerrit CL was deleted.
        return True
      if cl.patchset < current_details.earliest_equivalent_patchset:
        return True
    return False

  # Overrides 'PendingManager._commit_patch'
  def _commit_patch(self, attempt):
    """Tries to commit attempt.

    On transient errors with Gerrit RPCs, doesn't mutate attempt.
    On success or non-transient failure, changes attempt status appropriately.
    """
    # CQ can't ensure atomic submits of >1 CL. Neither can Gerrit.
    # Do the best we can via retries.
    for cl in attempt.cls_ordered_for_commit:
      # TODO(tandrii): do better by dfs-ing dep chains and submitting deepest
      # ones first.
      remaining_tries = _CL_SUBMIT_TRIES
      while True:
        remaining_tries -= 1
        err = self._submit_rpc(cl)
        if err is None:
          break
        fatal_reason = self._triage_submit_failure(cl, err.error_object)
        if fatal_reason:
          attempt.set_committed_state(
              base.AttemptCommitState.FAILED, fatal_reason)
          return
        if remaining_tries == 0:
          if len(attempt.cls) == 1:
            # If there is only 1 CL to submit, it's OK to postpone submission
            # for additional retries later.
            return
          attempt.set_committed_state(
              base.AttemptCommitState.FAILED,
              'Exhausted submission retries. Latest error: %s' % err)
          return
    attempt.set_committed_state(base.AttemptCommitState.COMMITTED)

  # Helper methods below.

  def _post_started_message(self, cl, attempt):
    """Ensures starting message has been posted to Gerrit.

    Avoids posting the message twice to a reasonable extent.

    Returns tuple (pickup_latency, error if any).
    """
    assert isinstance(cl, GerritCL), (cl, type(cl))
    # First, ensure we operate on fairly recent changes.
    # This method is normally called shortly after fetching newest Gerrit data,
    # in which case the following will be a noop, but otherwise it is very
    # useful refresh change details in case message was already posted.
    fresh, err = self._gerrit.get_change_details_cached(
        cl.change_info, max_cache_age=datetime.timedelta(minutes=1))
    if err:
      return None, err
    started_message = _find_cq_started_message(
        fresh, cl.triggered_at, cl.change_info.current_revision)
    if started_message:
      logging.debug('already posted starting message for %s', cl)
      return started_message.date - cl.triggered_at, None

    message, send_email = self._make_starting_message(cl, attempt)
    # NOTE: Until Gerrit implements "compare & comment" semantics for posting
    # comments, it's possible that CQ ends up posting this message more than
    # once.
    _, err1 = cl.add_comment(self._gerrit, message, send_email=send_email)
    # Comment might have been posted regardless of err1, aka submarine write.
    # Refresh CQ's cache of change details regardless of whether above operation
    # failed, and may have actually succeeded in Gerrit side anyway. Purge
    # change details cache, too, s.t. in case of network failures, CQ is more
    # likely to notice posted comment during next iteration (because Gerrit is
    # eventually consistent, even successful READ after WRITE doesn't guarantee
    # written data is read).
    fresh, err2 = self._gerrit.get_change_details_purge_cache(cl.change_info)
    if err1 or err2:
      logging.warn('failed to post or read starting message for %s', cl)
      return None, (err1 or err2)

    started_message = _find_cq_started_message(
        fresh, cl.triggered_at, cl.change_info.current_revision)
    if started_message:
      return started_message.date - cl.triggered_at, None

    logging.error('read after write gave stale Gerrit data for %s', attempt)
    # This should almost never happens, alert the trooper if happens to
    # frequently.
    errors.report_error_to_mon('failed-to-read-after-write')
    return None, 'failed to find starting message'

  def _make_starting_message(self, cl, attempt):
    chunks = [base.DRY_RUN_MSG_PREFIX if cl.dry_run else '']
    if cros_migration.is_for_legacy(cl, attempt.config_group):
      chunks[0] += 'CQ is analyzing the patch.'
    else:
      chunks[0] += 'CQ is trying the patch.'

    send_email = False
    patchset_title = cl.change_info.current_revision_info.title or ''
    if _is_patch_after_code_review(cl) and not cl.dry_run:
      chunks.append(
        'Note: The patchset sent to CQ was uploaded after this CL was approved.'
        '\n"%s" %s' % (patchset_title, _get_patchset_url(cl)))
      send_email = True

    chunks.append(self._get_status_url_or_reference(cl))
    chunks.append(_make_bot_data(
        'start', cl.triggered_at, cl.change_info.current_revision, attempt.cls))
    return '\n\n'.join(chunks), send_email

  def _submit_rpc(self, cl):
    """Attempts submitting attempt change.

    Returns None if CQ is sure it was submitted OR error otherwise.
    """
    _, err = self._gerrit.submit_revision(cl.change_info)
    if err is None:
      return None

    # The RPC call above retries submission on errors like HTTP 500.
    # However, Gerrit often raises 500 due to internal timeout waiting for
    # submission to complete. By the time CQ retries, change might actually be
    # submitted and now Gerrit would error because change has been merged
    # already. If we return such error as is, CQ would likely declare failure
    # and confuse its users.
    # So, check if this change was submitted.
    info, err2 = self._gerrit.get_change_details_purge_cache(cl.change_info)
    if err2:
      return err
    if info.status == gerrit_util.ChangeStatus.MERGED:
      # It is possible that somebody else submitted the change, but this is
      # unlikely enough that we presume CQ did it. If necessary, it's possible
      # to examine Change messages to see who actually did it.
      return None
    return err

  @staticmethod
  def _triage_submit_failure(cl, error):
    """Triages error into fatal and transient.

    If fatal, returns reason for failure to be sent to CQ user.
    Else, the error is considered transient, and None is returned.
    """
    alert_title = None
    fatal_reason = (
        'CQ experienced an internal error when committing your CL and '
        'the maintainers were notified. Sorry for the inconvenience.')
    try:
      raise error
    except requests.exceptions.RequestException:
      # Either network error or Gerrit doesn't respond within timeout.
      return None
    except gerrit_util.Error:
      errors.report_error_to_mon('failed-to-commit-patch')
      if error.response.status_code >= 500:
        # Likely transient Gerrit problem.
        return None
      if error.response.status_code == 409:
        # Either because change can't be merged, or this attempt isn't
        # the latest revision (patchset in CQ jargon).
        return (
            'Gerrit rejected submission with error: %s\n'
            'Hint: rebasing CL in Gerrit UI and re-submitting through CQ '
            'usually works') % (error.response.text)
      if error.response.status_code == 403:
        alert_title = 'CQ lacks submit permission'
        fatal_reason = (
            'CQ couldn\'t submit your CL because CQ is not allowed to do so '
            'in your Gerrit project config. Contact your project admin '
            'or Chrome Operations team https://goo.gl/f3mzjN')
      else:
        alert_title = 'Unexpected exception from Gerrit'
    except Exception:
      errors.report_error_to_mon('failed-to-commit-patch')
      alert_title = 'Unexpected CQ committing exception'

    if alert_title:
      alerts.SendAlert(
          alert_title,
          'Exception %s while committing %s: %s' % (type(error), cl, error))
    return fatal_reason


@attr.s(frozen=True, cmp=True, hash=False)
class _CandidateCLsTriageResult(object):
  ignored  = attr.ib(validator=attr.validators.instance_of(tuple), default=())
  grouped  = attr.ib(validator=attr.validators.instance_of(tuple), default=())
  unstable = attr.ib(validator=attr.validators.instance_of(tuple), default=())
  cros_cq  = attr.ib(validator=attr.validators.instance_of(tuple), default=())


def _triage_candidate_cls(cqed_changes):
  """Given the state of CQ'ed CLs from Gerrit, identifies which CQs should be
  active now.
  """
  triggered, ignored = _split_non_triggered(cqed_changes)
  singular, combinable = _partition_by_combinability(triggered)
  grouped, unstable = _partition_stabilizing(combinable)
  cros_cq, grouped = _partition_cros_legacy(grouped)
  return _CandidateCLsTriageResult(
      ignored=tuple(ignored),
      grouped=tuple(itertools.chain(([x] for x in singular), grouped)),
      unstable=tuple(unstable),
      cros_cq=tuple(cros_cq))


def _split_non_triggered(cqed_changes):
  """Returns two lists of triggered and not triggered changes."""
  # Although gerrit_util filters out all changes w/o CQ vote,
  # this check deals with rare but important condition.
  # If CQ wasn't granted rights to remove votes on CLs, then CQ cancels
  # a run using a comment, while CQ+1/+2 votes remains in place.
  # Even though this should mostly not happen, it's important not to choke on
  # such CLs.
  triggered, not_triggered = [], []
  for c in cqed_changes:
    if _is_cq_triggered(c.change_info):
      triggered.append(c)
      continue
    not_triggered.append(c)
    if _get_cq_self_canceled_tstamp(c.change_info):
      # TODO(tandrii): actually, we should try to remove the old CQ votes.
      logging.debug('skipping %s canceled via a comment', c)
    else:
      logging.error('unexpected CL %s labels %s', c, c.change_info.labels)
      alerts.SendAlert(
          subject='Unexpected CL made it to GerritPendingManager',
          message='CL %s. Labels: %s' % (c, c.change_info.labels),
          alert_key='cancel')
  return triggered, not_triggered


def _partition_by_combinability(triggered):
  """Returns two lists of singular and those which could be combined."""
  singular, combinable = [], []
  for c in triggered:
    if base.is_combine_cls_enabled(c.config_group):
      combinable.append(c)
    else:
      singular.append(c)
  return singular, combinable


def _partition_stabilizing(combinable):
  """Returns two lists of groups: already stable and those still stabilizing."""
  grouped, unstable = [], []
  for related_group in _partition_related(combinable):
    config_group = related_group[0].config_group
    assert all(config_group is c.config_group for c in related_group)
    assert base.is_combine_cls_enabled(config_group)

    delay = config_group.combine_cls.stabilization_delay.ToTimedelta()
    last_triggered = max(
        _get_cq_triggered_info(c.change_info).timestamp
        for c in related_group)
    if last_triggered + delay > zulu.now():
      unstable.append(related_group)
    else:
      grouped.append(related_group)
  return grouped, unstable


def _partition_related(combinable):
  """Returns disjoint groups of CLs which are dependencies of each other or have
  at least 1 shared dependency.
  """
  # Union-Find aka Disjoint-Set data structure.
  parent_of = {}

  def find(x):
    parent = parent_of.setdefault(x, x)
    if parent != x:
      parent = find(parent)
      parent_of[x] = parent
    return parent

  def union(x, y):
    px, py = find(x), find(y)
    if px != py:
      parent_of[px] = py

  key = lambda c: (c.hostname, c.number)
  for c in combinable:
    find(key(c))
    for d in c.dependencies:
      # Out of scope deps are ignored here,
      # they will be checked by gerrit_cq_ability verifier.
      if not d.outofscope:
        union(key(c), key(d))

  groups_by_root = {}
  for c in combinable:
    groups_by_root.setdefault(find(key(c)), []).append(c)
  return (tuple(v) for v in groups_by_root.itervalues())


def _partition_cros_legacy(grouped):
  """Returns two lists with groups to give away to CrOS legacy CQ and those to
  keep processing.

  CLs are given away to CrOS legacy only if all CLs in a group have
  Legacy-Commit-Queue+1 set. This way we keep CQ+1 or CQ+2 votes around.
  """
  cros_legacy, keep = [], []
  for group in grouped:
    if all(cros_migration.has_legacy_vote(cqed.change_info) for cqed in group):
      cros_legacy.append(group)
    else:
      keep.append(group)
  return cros_legacy, keep
