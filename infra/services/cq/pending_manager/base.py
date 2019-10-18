# coding=utf8
# Copyright 2012 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Commit queue manager class."""

import collections
import datetime
import enum
import hashlib
import itertools
import logging
import random
import re
import threading
import time

import attr

from infra_libs import ts_mon

from infra_internal.services.cq import alerts
from infra_internal.services.cq import async_push
from infra_internal.services.cq import errors
from infra_internal.services.cq import zulu
from infra_internal.services.cq.pb import cq_pb2
from infra_internal.services.cq.pending_manager import order_cls
from infra_internal.services.cq.utils import decorators
from infra_internal.services.cq.verification import base
from infra_internal.services.cq.verification import factory


# Prefix to use for all dry run messaging.
DRY_RUN_MSG_PREFIX = 'Dry run: '
WOULD_HAVE_COMMITTED = 'Dry run: This CL passed the CQ dry run.'
CQ_BIT_WAS_UNCHECKED = 'CQ bit was unchecked.'


def _unique_attempt_key(cls):
  triples = sorted(
      (cl.hostname, cl.number, (cl.triggered_at - zulu.EPOCH).total_seconds())
      for cl in cls)
  return '\x00'.join(str(x) for x in itertools.chain.from_iterable(triples))


@attr.s(frozen=True, repr=False)
class Candidate(object):
  """Candidate attempt.

  Contains 1+ CLs, which are tested all at once.
  """

  # Which ConfigGroup applies to all CLs.
  config_group = attr.ib(
      validator=attr.validators.instance_of(cq_pb2.ConfigGroup))
  # List of CLs forming attempt.
  # Sorted by decreasing triggered_at, ie most recently triggered first.
  cls = attr.ib(
      validator=attr.validators.instance_of(tuple),
      converter=lambda cls: tuple(CL.sort(cls)))

  @decorators.cached_property
  def unique_attempt_key(self):
    """A string uniquely identifying the attempt represented by this Candidate.
    """
    return _unique_attempt_key(self.cls)

  @decorators.cached_property
  def monitoring_attempt_key(self):
    """A string uniquely identifying the attempt represented by this Candidate
    used for monitoring.
    """
    return hashlib.sha224(self.unique_attempt_key).hexdigest()

  @property
  def triggered_at(self):
    """datetime.datetime of the most recently triggered candidate CL."""
    return self.cls[0].triggered_at

  def __repr__(self):
    return '%s(%s)' % (type(self).__name__, ', '.join(map(str, self.cls)))


@attr.s(frozen=True, repr=False)
class CL(object):
  hostname = attr.ib(validator=attr.validators.instance_of(basestring))
  number = attr.ib(validator=attr.validators.instance_of(int))
  patchset = attr.ib(validator=attr.validators.instance_of(int))
  earliest_equivalent_patchset = attr.ib(
      validator=attr.validators.instance_of(int))
  # Repository on a given hostname, e.g. "infra/infra".
  project = attr.ib(validator=attr.validators.instance_of(basestring))
  target_ref = attr.ib(validator=attr.validators.instance_of(basestring))
  description = attr.ib(validator=attr.validators.instance_of(basestring))
  # When CQ was triggered on this CL.
  triggered_at = attr.ib(
      validator=attr.validators.instance_of(datetime.datetime))
  dry_run = attr.ib(validator=attr.validators.instance_of(bool))
  # Email of triggering user.
  triggered_by = attr.ib(
      validator=attr.validators.instance_of((basestring, type(None))))
  # Email of CL ownering user.
  owner = attr.ib(
      validator=attr.validators.instance_of((basestring, type(None))))

  is_private = attr.ib(validator=attr.validators.instance_of(bool))
  filenames = attr.ib(validator=attr.validators.instance_of(tuple))
  dependencies = attr.ib(validator=attr.validators.instance_of(tuple))

  @property
  def locations(self):
    """Returns a list of locations for this CL."""
    return ['https://%s/%s/+/%s' % (self.hostname, self.project, f)
            for f in self.filenames]

  def __repr__(self):
    return '%s/%s' % (self.hostname, self.number)

  def get_url(self):
    return 'https://%s/%s' % (self.hostname, self.number)

  @classmethod
  def sort(cls, values):
    """Deterministic sort, ordering most recently triggered first."""
    return sorted(values, key=lambda cl: (zulu.EPOCH - cl.triggered_at, cl))

  def add_unique_comment_per_run(self, codereview_obj, comment, send_email):
    """Adds a comment to codereview if it hasn't been posted yet in this run.

    Same return type as codereview_obj.add_comment.
    """
    raise NotImplementedError()  # pragma: no cover

  def get_try_job_properties(self, patchset):
    """Returns a dictionary of properties for tryjobs for a given patchset."""
    raise NotImplementedError()

  def get_try_job_buildset(self, patchset):
    """Returns a list of values for a buildbucket buildset for tryjobs."""
    raise NotImplementedError()

  def get_try_job_valid_patchsets(self):
    """Returns patchsets whose tryjobs are considered valid for current attempt.
    """
    raise NotImplementedError()


class Attempt(base.Verified):
  """Attempt encapsulates 1+ CLs being processed by CQ.

  It starts with "trying the patch" message and ends with either:
   * external action canceling it, e.g., upload of new patchset in code review.
   * CQ committing CL if Full Run or declaring success of Dry Run.
   * CQ posting a message with failure reason, e.g. failed build or lack of
     approval on opened dependencies.
  """

  verifier_durations_metric = ts_mon.CumulativeDistributionMetric(
      'commit_queue/verifiers/durations',
      'Time taken by verifier executions.',
      [ts_mon.StringField('verifier')],
      bucketer=ts_mon.GeometricBucketer(10**0.04),
      units=ts_mon.MetricsDataUnits.SECONDS)

  def __init__(self, cls, config_group=None):
    super(Attempt, self).__init__()
    self._cls = tuple(CL.sort(cls))
    self._config_group = config_group

    self._passed_cq = False
    self._committed_state = AttemptCommitState.QUEUED
    self._commit_error_message = None
    self._has_custom_trybots = False
    self._sent_issue_metrics = False

    # Only used after a patch was committed. Keeping here for try job retries.
    self._failed_reason = {}

  @decorators.cached_property
  def unique_attempt_key(self):
    """A string uniquely identifying the attempt.

    Must be compatible with the same property of a Candidate.
    TODO(tandrii): embed Candidate in Attempt instead.
    """
    return _unique_attempt_key(self.cls)

  @decorators.cached_property
  def monitoring_attempt_key(self):
    """A string uniquely identifying the attempt used for monitoring."""
    return hashlib.sha224(self.unique_attempt_key).hexdigest()

  @property
  def attempt_start(self):
    """datetime.datetime of the most recently triggered candidate CL."""
    return self.cls[0].triggered_at

  # DEPRECATED properties.
  @property
  def description(self):
    return self.cls[0].description
  # END of DEPRECATED properties.

  class Mode(enum.Enum):
    DISAGREEMENT = 0  # .dry_run of attempt's CLs are in disagreement.
    DRY_RUN = 1
    FULL_RUN = 2

  @property
  def mode(self):
    dry_runs_count = sum(1 for cl in self.cls if cl.dry_run)
    if dry_runs_count == len(self.cls):
      return self.Mode.DRY_RUN
    if dry_runs_count == 0:
      return self.Mode.FULL_RUN
    return self.Mode.DISAGREEMENT

  @decorators.cached_property
  def cls_ordered_for_commit(self):
    """CLs in the order approximately minimizing the number of CLs which will be
    applied before their dependencies.

    For more, see `order_cls.optimize`.
    """
    return order_cls.optimize(self.cls)

  def set_has_custom_trybots(self, has_custom_trybots):
    self._has_custom_trybots = has_custom_trybots

  @property
  def has_custom_trybots(self):
    return self._has_custom_trybots

  def has_sent_issue_metrics(self):
    return self._sent_issue_metrics

  def mark_issue_metrics_as_sent(self):
    self._sent_issue_metrics = True

  def get_committed_state(self):
    return self._committed_state

  def set_committed_state(self, new_state, error_message=None):
    assert new_state in AttemptCommitState
    if new_state in (AttemptCommitState.COMMITTED, AttemptCommitState.FAILED):
      assert self._committed_state == AttemptCommitState.QUEUED
    self._committed_state = new_state
    if new_state == AttemptCommitState.FAILED:
      assert error_message
      self._commit_error_message = error_message
      self.set_failed_reason('failed-commit')

  def get_error_message(self):
    verifier_error_message = super(Attempt, self).get_error_message()
    if verifier_error_message:
      return verifier_error_message
    return self._commit_error_message

  def initialize_verifiers(self, expected_verifers):
    """Initializing verifiers.

    Must be called exactly once per attempt.
    """
    for verifier in expected_verifers:
      self.add_verification(verifier.name, verifier)

  def incremental_verify(self):
    """Runs verification.

    Designed to be called again and again, each verifier making incremental
    progress.
    """
    if self.get_state() == base.VerifierState.FAILED:
      return
    for name, v in sorted(self._verifications.items()):
      start = time.time()
      v.update()
      self.verifier_durations_metric.add(
          time.time() - start, {'verifier': name})
      if v.state == base.VerifierState.FAILED:
        # Any verifier failure is fatal.
        break

  def __repr__(self):
    return '%s(%s)' % (type(self).__name__, ', '.join(map(str, self._cls)))

  @property
  def passed_cq(self):
    """True when CL has passed CQ and is about to be closed/committed.

    This can be used to distinguish between CL being closed by the user
    (manual cancel) and by CQ. Note that even when this property is set to True,
    it is not guaranteed that underlying CLs will be submitted.
    """
    return self._passed_cq

  def mark_passed_cq(self):
    """Called by CommitterThread to mark attempt that has passed CQ."""
    self._passed_cq = True

  @property
  def failed_reason(self):
    return self._failed_reason

  def set_failed_reason(self, fail_type, failed_try_jobs=None):
    self._failed_reason.clear()
    self._failed_reason['fail_type'] = fail_type
    self._failed_reason['failed_try_jobs'] = failed_try_jobs

  def set_failed_verification(self, verifier, fail_type, failed_try_jobs=None):
    if not verifier:
      logging.error('%s failed by unknown verifier.', self)
      return
    self.set_failed_reason(fail_type, failed_try_jobs)
    self._failed_reason['verifier'] = verifier

  @property
  def cls(self):
    """Tuple of CLs forming this attempt."""
    return self._cls

  @property
  def config_group(self):
    """cq_pb2.ConfigGroup using which this attempt is being considered."""
    return self._config_group

  def is_combine_cls_enabled(self):
    """Returns whether additional CLs can be hypothetically combined with those
    in this attempt (resulting in a new attempt).
    """
    return is_combine_cls_enabled(self._config_group)

  def get_attempt_elapsed_time(self):
    return zulu.now() - self.attempt_start

  @property
  def locations(self):
    """Returns a list of locations modified by CLs in this attempt.

    Locations are strings in the following format:
      "<gerrit_url>/<gerrit_project>/+/<file in a CL>"
    """
    return list(itertools.chain.from_iterable(cl.locations for cl in self.cls))

  # To be implemented in subclasses.

  def get_try_job_changes(self):
    # TODO(tandrii): delete after buildbucket v2 migration.
    raise NotImplementedError()


class _AttemptsMap(object):
  """Multithread-safe map from attempt's unique key to Attempt object."""

  # MUST be overridden in subclasses with instance of ts_mon.GaugeMetric.
  _length_metric = None


  def __init__(self):
    assert isinstance(self._length_metric, ts_mon.GaugeMetric), type(
        self._length_metric)
    self._lock = threading.RLock()
    # maps unique_attempt_key to Attempt object.
    self._attempts = {}
    self._update_metrics()

  def add(self, attempt):
    """Adds given Attempt to the set overriding existing object if any."""
    assert isinstance(attempt, Attempt), (type(attempt), attempt)
    with self._lock:
      self._attempts[attempt.unique_attempt_key] = attempt
      self._update_metrics()

  def remove(self, attempt):
    assert isinstance(attempt, Attempt), (type(attempt), attempt)
    with self._lock:
      self._attempts.pop(attempt.unique_attempt_key, None)
      self._update_metrics()

  def get(self, unique_attempt_key):
    """Returns Attempt with given key or None if not found."""
    with self._lock:
      return self._attempts.get(unique_attempt_key)

  def __contains__(self, attempt):
    assert isinstance(attempt, Attempt), (type(attempt), attempt)
    return self.get(attempt.unique_attempt_key) is attempt

  def iterate(self):
    """Returns new list of Attempts."""
    with self._lock:
      return list(self._attempts.values())

  def _update_metrics(self):
    with self._lock:
      self._length_metric.set(len(self._attempts))

  def __len__(self):
    return len(self._attempts)

  def __bool__(self):
    with self._lock:
      return bool(self._attempts)


class ActiveAttempts(_AttemptsMap):
  _length_metric = ts_mon.GaugeMetric(
      'commit_queue/length',
      'Number of attempts being processed',
      None)


class ReadyToCommitCLs(_AttemptsMap):
  _length_metric = ts_mon.GaugeMetric(
      'commit_queue/ready_to_commit/length',
      'Number of attempts ready to commit',
      None)


class AttemptCommitState(enum.Enum):
  """The state of Attempt in committer thread.

  Should not be confused with Attempt.get_state(),
  which is VerifierState used by PendingManager.
  """
  QUEUED = 0
  FAILED = 1
  COMMITTED = 2


class CommitterThread(object):
  """Committer thread to commit patchsets in a separate thread."""

  commits_counter = ts_mon.CounterMetric('commit_queue/commits',
      'Number of commits made to the repository',
      [ts_mon.StringField('status')])

  @classmethod
  def initialize_metrics(cls):
    cls.commits_counter.set(0, {'status': 'success'})
    cls.commits_counter.set(0, {'status': 'failure'})

  def __init__(self, ready_cls, commit_patch, status_app, submit_options):
    self._ready_attempts = ready_cls
    self._commit_patch = commit_patch
    self._status_app = status_app
    self._submit_options = submit_options
    assert self._submit_options.max_burst >= 0
    assert (self._submit_options.burst_delay.ToTimedelta() >=
        datetime.timedelta())
    # Records commit timestamps for enforcement of submit_options.
    # Every time CQ commits something, it adds the commit time to this list.
    # When we check to see if we're throttled, we remove all timestamps from
    # here which are under the burst duration, and see how many committed things
    # are left. If that's <= max_burst, then we're throttled.
    # See _throttl() method.
    self._commit_timestamps = []
    self._cv = threading.Condition()
    self._done = False
    self._testing_loop_start_notifier = threading.Condition()
    self._thread = None
    self._init_thread()

  def _init_thread(self):
    self._thread = threading.Thread(
        target=self._work, name='committer_thread')
    self._thread.daemon = True
    self._thread.start()

  def _work(self):
    while not self._done:
      # This is only for testing s.t. testing thread can wait on this thread's
      # progress.
      with self._testing_loop_start_notifier:
        self._testing_loop_start_notifier.notifyAll()

      queued = [p for p in self._ready_attempts.iterate()
                if p.get_committed_state() == AttemptCommitState.QUEUED]
      waiting_reason = None
      if not queued:
        waiting_reason = 'has no attempts ready to commit'
      else:
        logging.debug('Ready queue has %d changes waiting for commit',
                      len(queued))
        if self._throttle(queued):
          waiting_reason = 'is throttling'
      if waiting_reason:
        logging.debug('Committer thread %s, taking a short nap', waiting_reason)
        with self._cv:
          if not self._done:
            # When new changes to submit are available, the |notify| method
            # should be called which will wake this thread up.
            # Still, limit sleep s.t. this thread logs something every ~5s.
            self._cv.wait(5.0)
        continue
      # Intentionally select random element from the queue to avoid 1
      # pathological CL blocking all others. For example, if one CL is so huge
      # that CQ chokes trying to commit it, shuffling will increase chances of
      # others CLs not be blocked forever thanks to CQ restarts.
      self._try_committing(random.choice(queued))
    logging.info('Committer thread is done.')

  def _try_committing(self, attempt):
    logging.info('Committer thread is processing %s.', attempt)
    self._status_app.send_patch_event(attempt, 'patch_committing')
    try:
      self._commit_patch(attempt)
    except Exception as e:
      # Note: this doesn't mean that attempt's attempt has aborted.
      #       If attempt.set_failed_reason was called, then yes,
      #       else, the PendingManager may re-add the same logical attempt
      #       (though different object) to the queue.
      #       This is important to allow us retry on transient errors.
      logging.exception('Error while committing %s: %s', attempt, e)

    if attempt.get_committed_state() != AttemptCommitState.COMMITTED:
      # TODO(tandrii): change commits_counter to differentiate fatal failures
      # from the transient ones.
      self.commits_counter.increment(fields={'status': 'failure'})
      return
    self.commits_counter.increment(fields={'status': 'success'})
    self._status_app.send_patch_event(attempt, 'patch_committed')
    # Record the latest commit has succeeded for commit throttling,
    # if it is enabled.
    if self._submit_options.max_burst > 0:
      self._commit_timestamps.append(self._now())
    PendingManager.update_issue_metrics_for_finished_attempt(attempt)

  @staticmethod
  def _now():
    # For testing convenience.
    return time.time()

  def _throttle(self, queued):
    """Returns True if a commit should be delayed."""
    # TODO(tandrii): this should instead return how many seconds.
    if self._submit_options.max_burst <= 0:
      return False
    cutoff = (self._now() -
        self._submit_options.burst_delay.ToTimedelta().total_seconds())
    # Clean up all timestamps before cutoff.
    self._commit_timestamps = [x for x in self._commit_timestamps if x > cutoff]
    if len(self._commit_timestamps) < self._submit_options.max_burst:
      return False
    message = (
        'Patch is ready to commit, but the CQ is delaying it because '
        'CQ has already submitted %d patches in the last %s' %
        (self._submit_options.max_burst, self._submit_options.burst_delay))
    for attempt in queued:
      self._status_app.send_patch_event(attempt, 'patch_throttled', message)
    return True

  def notify(self):
    """Wake up committer thread."""
    with self._cv:
      self._cv.notify()

  def close(self):
    with self._cv:
      self._done = True
      self._cv.notify()
    self._thread.join()


class PendingManager(object):
  """Fetches CLs, runs through verifiers CLs, then commits them."""

  FAILED_NO_MESSAGE = (
      'Commit queue patch verification failed without an error message.\n'
      'Something went wrong, probably a crash, a hickup or simply\n'
      'the monkeys went out for dinner.')

  attempts_count_metric = ts_mon.CounterMetric('commit_queue/attempts/count',
      'Count of CQ attempts.',
      [ts_mon.StringField('status'),
       ts_mon.BooleanField('has_custom_trybots'),
       ts_mon.BooleanField('committed')])

  attempt_duration_bucket_width = 5 * 60 * 1000  # Five minutes in ms
  pending_durations_metric = ts_mon.NonCumulativeDistributionMetric(
      'commit_queue/pending_attempts/durations',
      'Distribution of the amount of time that currently active attempts '
      'have been in the CQ',
      None,
      bucketer=ts_mon.FixedWidthBucketer(attempt_duration_bucket_width),
      units=ts_mon.MetricsDataUnits.MILLISECONDS)
  completed_durations_metric = ts_mon.CumulativeDistributionMetric(
      'commit_queue/completed_attempts/durations',
      'Amount of time taken to process completed attempts.',
      [ts_mon.StringField('status'),
       ts_mon.BooleanField('has_custom_trybots'),
       ts_mon.BooleanField('committed')],
      bucketer=ts_mon.FixedWidthBucketer(attempt_duration_bucket_width),
      units=ts_mon.MetricsDataUnits.MILLISECONDS)

  cq_pickup_latency_distribution_metric = ts_mon.CumulativeDistributionMetric(
      'commit_queue/pickup_latency/durations',
      'Time between triggering CQ and when CQ processing actually starts',
      None,
      bucketer=ts_mon.GeometricBucketer(10**0.04),
      units=ts_mon.MetricsDataUnits.SECONDS)

  failed_get_candidates_metric = ts_mon.GaugeMetric(
      'commit_queue/get_candidates/failures',
      'Counts number of consecutive failures to fetch candidates',
      None)

  @classmethod
  def update_issue_metrics_for_finished_attempt(cls, attempt):
    if attempt.has_sent_issue_metrics():
      return

    fields = {
        'has_custom_trybots': attempt.has_custom_trybots,
        'committed': (attempt.get_committed_state() ==
                      AttemptCommitState.COMMITTED),
        'status': ('success'
                   if attempt.get_state() == base.VerifierState.SUCCEEDED
                   else 'failure'),
    }
    duration = attempt.get_attempt_elapsed_time().total_seconds() * 1e3
    cls.attempts_count_metric.increment(fields)
    if duration is not None:
      cls.completed_durations_metric.add(duration, fields)
    attempt.mark_issue_metrics_as_sent()

  def __init__(self, config, rpc_clients, tryjob_cancelator):
    """
    Args:
      config: current CQ proto config.
      rpc_clients: (service_util.RPCClients) contains clients for use by
        verifiers and this manager.
      tryjob_cancelator: (tryjob_cancelator.Cancelator) keeps track of tryjobs
        for potential cancelation.
    """
    self._config = config
    self._rpc_clients = rpc_clients
    self._status_app = self._rpc_clients.status_app
    self._tryjob_cancelator = tryjob_cancelator

    self._cached_draining_start_time = None

    # All active attempts being processed by CQ.
    self._active_attempts = ActiveAttempts()

    # Subset of active attempts which are ready to be committed.
    # Shared with CommitterThread.
    self._ready_attempts = ReadyToCommitCLs()

    self._committer_thread = CommitterThread(
        self._ready_attempts,
        self._commit_patch,
        self._status_app,
        self._config.submit_options)

    self._prior_get_candidate_failures = 0

    # Necessary for @errors.track_exceptions decorator on this class methods.
    self.error_manager = errors.ErrorManager('PendingManager')

    self._status_app.send_cq_start(self._config)

  @property
  def config_revision(self):
    return self._config.revision

  @classmethod
  def reset_metrics_for_unittest(cls):
    cls.attempts_count_metric.reset()

  def look_for_new_attempts(self):
    """Syncs with codereview and maintains corresponding set of active attempts.
    """
    # Invariant check.
    self._ensure_ready_subset_of_active()

    candidates, error = self._get_candidates()
    if error:
      self._prior_get_candidate_failures += 1
      self.failed_get_candidates_metric.set(self._prior_get_candidate_failures)
      return error
    self._prior_get_candidate_failures = 0
    self.failed_get_candidates_metric.set(0)

    # Compute diff between what should and is being processed first,
    # NOTE: the same CL can be in both candidates and in self._active_attempts
    # and yet correspond to different items. For example, user may upgrade from
    # dry run to full run, which requires new CQ attempt.
    by_key = collections.defaultdict(lambda: [None, None])
    for candidate in candidates:
      by_key[candidate.unique_attempt_key][0] = candidate
    for attempt in self._active_attempts.iterate():
      by_key[attempt.unique_attempt_key][1] = attempt

    to_add, to_abort = [], []
    for _, (candidate, attempt) in sorted(by_key.items()):
      if candidate is None:
        to_abort.append(attempt)
      elif attempt is None:
        to_add.append(candidate)

    # Notify tryjob_cancelator ASAP of the CLs in play.
    self._tryjob_cancelator.on_attempts_update(to_abort, to_add)

    for attempt in to_abort:
      if not attempt.passed_cq:
        # CL has not passed CQ yet, so CQ didn't commit this CL => attribute the
        # end of CQ attempt to manual cancelation by a user.
        attempt.set_failed_reason('manual-cancel')
        self._status_app.send_patch_failed_event(attempt, CQ_BIT_WAS_UNCHECKED)
      # In any case, stop processing this CL.
      PendingManager.update_issue_metrics_for_finished_attempt(attempt)
      self._remove_attempt(attempt)

    for candidate in to_add:
      try:
        self._add_candidate(candidate)
      except Exception:
        # Don't let failure of adding 1 candidate block others,
        # but page a trooper if it keeps happening.
        errors.report_error_to_mon('failed-to-add-a-candidate')
        logging.warn('failed to add a candidate %s', candidate)

    # Invariant check.
    self._ensure_ready_subset_of_active()
    return None

  # NOTE: track_exceptions takes care of logging, tracking, and alerting if
  # necessary on exceptions.
  @errors.track_exceptions
  def _add_candidate(self, candidate):
    # TODO(tandrii): draining should happen **after** attempt start
    # by avoiding the start of tryjobs.
    draining_start_time = self._get_draining_start_time()
    if candidate.triggered_at >= draining_start_time:
      # TODO(tandrii): notify users about this with a unique comment.
      logging.info('ignoring %s after drain time (%s): %s',
                   candidate, draining_start_time, candidate.triggered_at)
      return

    attempt, pickup_latencies, err = self._start_verification(candidate)
    if err:
      logging.warn('failed to start attempt of %s, will retry later', candidate)
      return

    for pickup_latency in pickup_latencies:
      self.cq_pickup_latency_distribution_metric.add(
          pickup_latency.total_seconds())
    self._active_attempts.add(attempt)
    self._status_app.send_patch_event(attempt, 'patch_start')
    logging.info('added new %s to queue', attempt)

    # Initialize all necessary verifiers.
    logging.debug('%s verifiers config %s', attempt,
                  attempt.config_group.verifiers)
    verifiers = factory.create_from_config(
        attempt.config_group.verifiers,
        self._rpc_clients,
        attempt)
    attempt.initialize_verifiers(verifiers)

  def _process_stale_attempt(self, attempt):
    """Called when an attempt is no longer useful

    Returns error or None.
    """
    logging.debug('TODO: Canceling jobs for attempt %s', attempt)
    return None

  def _get_draining_start_time(self):
    """Returns currently configured draining start time.

    If not configured, returns time far in the future.
    """
    if self._cached_draining_start_time is None:
      # Default to far ahead in the future, meaning no draining.
      value = zulu.now() + datetime.timedelta(hours=24*365*10)
      if self._config.draining_start_time:
        try:
          value = zulu.parse_stiptime(self._config.draining_start_time)
        except (ValueError, TypeError):
          logging.exception('failed to parse draining_start_time %r',
                            self._config.draining_start_time)
      self._cached_draining_start_time = value
    return self._cached_draining_start_time

  def verify_attempts_incrementally(self):
    """Runs incremental verification on each of the current attempts."""
    for attempt in self._active_attempts.iterate():
      try:
        self._incremental_verify(attempt)
      except Exception:
        # Don't let failure of one attempt block others,
        # but page a trooper if it keeps happening.
        errors.report_error_to_mon('failed-to-incrementally-verify')
        logging.exception('failed to incrementally verify %s', attempt)
        # Send failure email regardless.
        alerts.SendAlert(
            'Exception escaped _incremental_verify',
            'Check corresponding logs.',
            # Reduce spam by de-duping likely similar errors happening all
            # the time due to looping.
            alert_key='failed-to-incrementally-verify')

  @errors.track_exceptions
  def _incremental_verify(self, attempt):
    attempt.incremental_verify()

  @errors.track_exceptions
  def _is_ready_to_commit(self, attempt):
    """Returns whether Attempt should be in ready_queue."""
    if attempt.get_committed_state() == AttemptCommitState.FAILED:
      self._fail_attempt(attempt, attempt.get_error_message())
      return False

    state = attempt.get_state()
    if state.is_processing():
      return False

    if state == base.VerifierState.FAILED:
      self._fail_attempt(
          attempt, attempt.get_error_message() or self.FAILED_NO_MESSAGE)
      return False

    assert state == base.VerifierState.SUCCEEDED
    logging.debug('%s has state=SUCCEEDED', attempt)
    # Checks if attempt is ready to be committed and posts events.
    if attempt.postpone():
      # Here we assume that only reason to postpone committing a CL is a
      # closed tree. This was true when this code was written, but may change
      # in the future, so we may need to adapt this code.
      self._status_app.send_patch_event(
          attempt, 'patch_tree_closed', attempt.why_postpone())
      return False

    logging.info('%s has passed CQ verifications', attempt)
    self._status_app.send_patch_event(attempt, 'patch_ready_to_commit')
    attempt.mark_passed_cq()
    assert attempt.mode != attempt.Mode.DISAGREEMENT
    if attempt.mode == attempt.Mode.DRY_RUN:
      self._on_cancel(attempt, WOULD_HAVE_COMMITTED)
      return False
    return True

  def _sync_with_ready_attempts(self, attempt):
    """Adds or removes given attempt from _ready_attempts as necessary."""
    remove_reason = 'no longer ready'
    try:
      add = self._is_ready_to_commit(attempt)
    except Exception as exc:
      # Err on the safe side -- if there is a problem, remove from
      # the _ready_attempts first, as it can always be re-added later.
      add = False
      remove_reason = str(exc)
    if not add and attempt in self._ready_attempts:
      logging.info(
          'Removing %s from _ready_attempts due to %s', attempt, remove_reason)
      self._ready_attempts.remove(attempt)
    if add and attempt not in self._ready_attempts:
      logging.info('Adding %s to _ready_attempts', attempt)
      self._ready_attempts.add(attempt)

  def scan_results(self):
    """Scans attempts that can be committed or discarded."""
    # Invariant check.
    self._ensure_ready_subset_of_active()
    for attempt in self._active_attempts.iterate():
      self._sync_with_ready_attempts(attempt)
    if self._ready_attempts:
      self._committer_thread.notify()
    self._report_pending_durations()
    self._tryjob_cancelator.on_active_attempts(self._active_attempts.iterate())

  def _ensure_ready_subset_of_active(self):
    """Asserts and corrects if necessary invariant of ready CLs being subset of
    CLs currently being processed.
    """
    corrected = False
    for attempt in self._ready_attempts.iterate():
      if attempt not in self._active_attempts:
        corrected = True
        logging.error('FIXME: %s is in ready but not in active ones', attempt)
        self._ready_attempts.remove(attempt)
        continue
    if corrected:
      alerts.SendAlert(
          'Invariant failure: ready CLs not a subset of active CLs',
          'Check corresponding logs.',
          alert_key='invariant-ready-active-failure')

  def _report_pending_durations(self):
    durations_dist = ts_mon.Distribution(ts_mon.GeometricBucketer())
    for attempt in self._active_attempts.iterate():
      duration = attempt.get_attempt_elapsed_time().total_seconds() * 1e3
      if duration is not None:
        durations_dist.add(duration)
    self.pending_durations_metric.set(durations_dist)

  def _remove_attempt(self, attempt):
    """Removes an attempt from currently active ones."""
    logging.debug('_remove_attempt(%s)', attempt)
    self._status_app.send_patch_event(attempt, 'patch_stop')
    # NOTE: attempt may already be in ready_queue and being processed
    # by committer thread, which may in fact be currently waiting for codereview
    # to submit this CL. This thread doesn't care about this since it can't
    # cancel submit RPC in progress in codereview servers. So, just remove
    # attempt from ready_queue.
    self._ready_attempts.remove(attempt)  # ignores if not there.
    self._active_attempts.remove(attempt)

  def _fail_attempt(self, attempt, message):
    """Aborts CQ attempt with a given message posted to codereview."""
    logging.debug('_fail_attempt(%r, %s)', attempt, message)
    self._status_app.send_patch_failed_event(attempt, message)
    if attempt.mode == attempt.Mode.DRY_RUN:
      message = DRY_RUN_MSG_PREFIX + message
    try:
      self._on_cancel(attempt, message)
      PendingManager.update_issue_metrics_for_finished_attempt(attempt)
    finally:
      self._remove_attempt(attempt)

  def close(self):
    """Sends cq_stop event and stops committer thread."""
    self._status_app.send_cq_stop(self._config)
    self._committer_thread.close()
    self._tryjob_cancelator.close()
    # Waits for all events to be sent.
    self._status_app.close()

  def _get_status_url_or_reference(self, cl):
    """Returns url to CQ status, or just reference if not configured."""
    if self._status_app.url:
      return 'Follow status at: %s/v2/patch-status/%s/%s/%s' % (
          self._status_app.url, cl.hostname, cl.number, cl.patchset)
    return ''

  def _is_attempt_stale(self, attempt):
    """Returns True if a CQ attempt is no longer useful.
    """
    # TODO(tandrii): replace 24h with a CQ-wide constant.
    return attempt.attempt_start + datetime.timedelta(hours=24) < zulu.now()

  #
  # The following methods must be implemented by subclasses.
  #

  def _on_cancel(self, attempt, message):
    """Called either on success of dry run or failure of either full or dry run.

    Expects subclass to undo the trigger of this attempt.

    Errors can be ignored, because even if trigger remains active, CQ would
     (1) discover this attempt again,
     (2) re-evaluate it
     (3) if cancelation is still necessary (e.g. tryjob failed),
         call this again.
    """
    raise NotImplementedError()

  def _get_candidates(self):
    """Queries codereview for a list of Candidates.

    Returns: (candidates, error)
      candidates: (list) A list of 'Candidate' instances representing
          CLs on which CQ should be working.
      error: (Error) An error, or 'None' if there was no error.
    """
    raise NotImplementedError()

  def _start_verification(self, candidate):
    """Called on start of CQ attempt.

    Implementations use this to notify user through codereview that CQ has
    indeed picked up a new attempt.

    NOTE: must be idempotent. It's possible that after CQ process restart, this
    method is called again, so implementations must take care to avoid duplicate
    posts.

    Returns tuple of:
      * Attempt: newly constructed attempt
      * [datetime.timedelta]: list of latencies for reporting to
        cq_pickup_latency_distribution_metric (see its doc) for each CL in an
        attempt.
      * error
    """
    raise NotImplementedError()

  def _commit_patch(self, attempt):
    """Called to commit all CLs of this attempt.

    Success or permanent failure should be communicated by
    calling attempt.set_committed_state()
    """
    raise NotImplementedError()


def is_combine_cls_enabled(cg):
  """Returns whether CQ should group CLs in this ConfigGroup.

  Args:
    cg (cq_pb2.ConfigGroup): ConfigGroup.
  """
  return (
      cg.HasField('combine_cls') and
      cg.combine_cls.HasField('stabilization_delay') and
      (cg.combine_cls.stabilization_delay.ToTimedelta() >=
       datetime.timedelta()))
