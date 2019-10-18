# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Provides tryjob cancelation helpers."""

import collections
import datetime
import itertools
import json
import logging
import os
import re
import threading

import attr
import enum

from infra_libs import ts_mon

from infra_internal.services.cq import gerrit_util
from infra_internal.services.cq.verification import base
from infra_internal.services.cq import zulu
from infra_internal.services.cq.pb import cq_pb2


# CQ won't monitor builds which were created > this long ago.
_TOO_OLD_TO_CARE_INTERVAL = datetime.timedelta(hours=48)

# Interval between refreshing Gerrit CLs and Buildbucket builds.
_REFRESH_INTERVAL = datetime.timedelta(minutes=10)

# Although Gerrit CLs are refreshed every _REFRESH_INTERVAL,
# it's done through the gerrit_util's cache
# (to avoid excessive load on Gerrit). This constant defines
# how much staleness is tolerable.
_GERRIT_MAX_CACHE_STALENESS = datetime.timedelta(seconds=5)

# As of 2019-06-20, canceling 25 builds safely finished in <30s.
_BATCH_CANCEL_MAX_BUILDS = 25

_ZERO_TIMEDELTA = datetime.timedelta(0)


class Cancelator(object):
  """Tracks builds triggered by CQ and cancels them as necessary. Thread-safe.

  Persists its state across CQ restarts using filesystem for persistence.

  Errors loading/saving the state are logged but otherwise ignored.

  Only CQ-triggered tryjobs are tracked. Tryjobs triggered via Gerrit UI, `bb`,
  `git cl try` and other tooling, even if re-usable by CQ, are left alone.

  Only not yet completed tryjobs are tracked (otherwise cancelation is a noop),
  which provides natural boundary on RAM usage.

  Safe to call from multiple threads.

  Args:
    config (project_utils.ProjectConfig): CQ config.
    work_dir (str|NoneType): abs path to filesystem where CQ may persist data
      (no guarantees, however) across restarts.
      If set to None, disables persistence.
  """

  _metric_active_builds = ts_mon.GaugeMetric(
      'commit_queue/tryjob_cancelator/active_builds',
      'Number of builds currently monitored',
      None)

  _metric_canceled_builds = ts_mon.CounterMetric(
      'commit_queue/try_jobs/canceled',
      'Number of try jobs canceled by CQ.',
      None)

  def __init__(self, config, work_dir):
    assert not isinstance(config, basestring)
    self._state_filename = None
    if work_dir is not None:
      self._state_filename = os.path.join(
          work_dir, config.project + '.cancelator.v1')
    self._config = config
    self._rpc_clients = None  # Injected later via start()

    self._lock = threading.RLock()  # Guards access to all attrs below.
    # Re-use the lock to avoid using a second lock needlessly.
    # This will be signalled to wake up the thread doing _background_work().
    self._has_work_to_do = threading.Condition(self._lock)

    # A map of Buildbucket build id (BB ID) to _BuildDetails.
    # Only records tryjobs here which may be potentially canceled by CQ in the
    # future.
    self._builds = {}

    # The CL index maps CLs (uniquely identified by host+number) to active
    # builds associated with the CL (note: 1 build may be associated with
    # >1 CL). This is important because when a new patchset is added for a CL,
    # it may make existing tryjobs no longer useful, which is when CQ would
    # consider canceling them.
    self._cl_index = collections.defaultdict(_CLBuilds)

    self._closed = False
    self._thread = None

    self._test_work_iteration_done = None  # Used by tests only.
    self._test_work_iteration_count = None # Used by tests only.

    self._recover()
    self._metric_active_builds.set(len(self._builds))

  @classmethod
  def fake(cls, config):
    """Returns a Cancelator object which won't have side effects beyond its own
    state. Used in tests.
    """
    obj = cls(config, None)
    obj._test_work_iteration_done = threading.Condition()
    obj._test_work_iteration_count = 0
    return obj

  def start(self, rpc_clients):
    assert rpc_clients
    with self._lock:
      assert not self._rpc_clients, 'must only be called once'
      assert not self._thread, 'must only be called once'
      self._rpc_clients = rpc_clients
      self._thread = threading.Thread(
          name='t-cancelator',
          target=self._background_work)
      self._thread.daemon = True
      self._thread.start()

  def close(self):
    """Tells cancelator to stop its work and save its state."""
    with self._lock:
      self._closed = True
      self._persist()
      self._has_work_to_do.notify()
    if self._thread:
      self._thread.join()

  def on_known_build(self, build, attempt=None):
    """Adds build identified by Buildbucket ID for consideration.

    OK to call multiple times for the same build.
    No restrictions on corresponding build and its state.

    Cancelator will decide if build is worth tracking.

    Args:
      build (dict): build details of v1 Buildbucket API `search` or `batch`
        schedule calls.
      attempt (base.Attempt|NoneType): associated attempt, if known.
    """
    assert isinstance(build, dict), (type(build), build)
    build_id = int(build['id'])
    should_watch = self._should_watch(build, attempt)

    with self._lock:
      details = self._builds.get(build_id)
      if not should_watch and not details:
        return
      if not should_watch:
        self._unwatch_if_exists(build_id)
        return
      if not details:
        self._watch(build_id, build, attempt)
        return
      had_cls = details.cls
      details.maybe_update(build, attempt)
      if details.cls and not had_cls:
        self._add_to_cl_index(build_id, details.cls)

  def on_active_attempts(self, attempts):
    """Lets cancelator know that given attempt is still active."""
    # An active attempt is one where each CL in the attempt has an up-to-date
    # patchset, i.e. there are no new patchsets after the attempt started,
    # so there is no need for the Cancelator to refresh the CLs.
    with self._lock:
      if self._on_fresh_cls_locked(
          {(cl.hostname, cl.number): cl for cl in _iter_cls_of(attempts)}):
        self._has_work_to_do.notify()

  def on_attempts_update(self, attempts_to_abort, candidates_to_start):
    """Lets cancelator know of the attempts about to be aborted and the
    candidates soon to be promoted to attempt.
    """
    if not attempts_to_abort and not candidates_to_start:
      # Most CQ iterations, there is no change to the set of attempts,
      # avoid acquiring the lock.
      return
    # A candidate ready to be promoted means each CL in it must have
    # up-to-date patchset, so there is no need to refresh such CLs by
    # cancelator.
    fresh_cls = {(cl.hostname, cl.number): cl
                 for cl in _iter_cls_of(candidates_to_start)}
    maybe_stale_cls_keys = set((cl.hostname, cl.number)
                               for cl in _iter_cls_of(attempts_to_abort))
    maybe_stale_cls_keys.difference_update(fresh_cls)
    with self._lock:
      # NOTE: don't use 'or' because both _on_* should be executed.
      if True in (self._on_fresh_cls_locked(fresh_cls),
                  self._on_maybe_stale_cls_locked(maybe_stale_cls_keys)):
        self._has_work_to_do.notify()

  def get_active_build_ids(self):
    """Returns a list of Buildbucket build IDs which are currently monitorred
    for possible future cancelation.
    """
    with self._lock:
      return self._builds.keys()

  # Implementation.

  def _should_watch(self, build, attempt=None):
    if attempt:
      if (attempt.config_group.verifiers.tryjob.cancel_stale_tryjobs !=
          cq_pb2.YES):
        return False
      if base.should_avoid_canceling_tryjobs(attempt):
        return False
    if build['status'] not in ('SCHEDULED', 'STARTED'):
      return False
    if 'category:cq_experimental' in build.get('tags', []):
      return False
    return True

  def _watch(self, build_id, build, attempt):
    details = _BuildDetails(build_id)
    details.maybe_update(build, attempt)
    assert build_id not in self._builds
    self._builds[build_id] = details
    self._metric_active_builds.set(len(self._builds))
    self._add_to_cl_index(build_id, details.cls)

  def _unwatch_if_exists(self, build_id):
    details = self._builds.pop(build_id, None)
    if not details:
      return False
    self._metric_active_builds.set(len(self._builds))
    if details.cls:
      self._remove_from_cl_index(details.build_id, details.cls)
    return True

  def _unwatch_many_if_exist(self, build_ids):
    """Removes all existing build_ids and returns how many were removed."""
    return sum(self._unwatch_if_exists(b) for b in build_ids)

  def _add_to_cl_index(self, build_id, cls):
    now = zulu.now()
    for cl in cls:
      self._cl_index[(cl.hostname, cl.number)].add_build(cl, build_id, now)

  def _remove_from_cl_index(self, build_id, cls):
    for cl in cls:
      k = (cl.hostname, cl.number)
      clb = self._cl_index.get(k)
      if clb:
        clb.discard_build(cl.patchset, build_id)
        if not clb.patchset_builds:
          self._cl_index.pop(k)  # Remove CLs w/o associated builds.

  def _on_fresh_cls_locked(self, cls_dict):
    """Updates _cl_index based on new earliest_equivalent_patchset for some CLs.

    Args:
      cls_dict (dict): maps CL key to either:
        * gerrit_util.ChangeInfo
        * pending_manager.base.CL
        * pending_manager.base.CandidateCL
        * None, which means CL was deleted from Gerrit
          (or CQ lost access, which is much less likely)

    Returns whether background thread may need to do some work as a result.
    """
    now = zulu.now()
    notify = False
    for cl_key, v in cls_dict.iteritems():
      clb = self._cl_index.get(cl_key)
      if clb is None:
        continue
      clb.refreshed_at = now

      if v is None:
        # CL was deleted.
        clb.active = False
        # Keep its clb.may_cancel as it was when CL still existed.
        notify = True
        continue

      if isinstance(v, gerrit_util.ChangeInfo) and clb.update_active(v.status):
        notify = True
        # Unlike deleted case, proceed below since CL details are known.

      if clb.may_cancel is None:
        # Since CQ restarts on config change, check whether config applicable to
        # this CL allows cancelation only once.
        config_group = self._config.get_config_group(
            'https://' + v.hostname, v.project, v.target_ref)
        clb.may_cancel = (
            config_group is not None and
            config_group.verifiers.tryjob.cancel_stale_tryjobs == cq_pb2.YES)
        if not clb.may_cancel:
          logging.debug('CQ no longer may cancel builds on %s', v)
          notify = True
          continue

      if base.should_avoid_canceling_tryjobs(v):
        # The latest patchset has a "CQ-Do-Not-Cancel-Tryjobs: true" flag in the
        # CL description.
        clb.may_cancel = False
        notify = True
      elif ((v.earliest_equivalent_patchset > clb.earliest_equivalent_patchset)
            or not clb.active):
        # Either:
        #  * new substantially different patchset has been uploaded since what
        #    was known to cancelator
        #  * CL is considered inactive.
        clb.earliest_equivalent_patchset = v.earliest_equivalent_patchset
        notify = True
        clb.may_cancel = True
    # TODO(tandrii): one could actually give exact set of CLs whose tryjobs
    # may need to be canceled to the background worker, if it starts
    # consuming too much CPU.
    return notify

  def _on_maybe_stale_cls_locked(self, maybe_stale_cls_keys):
    """Marks given CLs for ASAP refresh by background worker.

    Returns whether background worker thread has work to do.
    """
    # Does so by moving corresponding _CLBuilds.refreshed_at back.
    refresh_asap = zulu.now() - _REFRESH_INTERVAL
    notify = False
    for cl_key in maybe_stale_cls_keys:
      clb = self._cl_index.get(cl_key)
      if clb:
        clb.refreshed_at = refresh_asap
        notify = True
    return notify

  def _persist(self):
    """Stores state to filesystem."""
    if not self._state_filename:
      return
    ids = sorted(self.get_active_build_ids())
    try:
      # Write to temp file first, s.t. on failures prior file isn't overwritten.
      tmp = self._state_filename + '.tmp'
      with open(tmp, 'wb') as f:
        json.dump({'ids': ids}, f)
      # Now move file, which should be atomic on Linux's ext4,
      # making it more likely that either old OR the new version will remain on
      # disk.
      os.rename(tmp, self._state_filename)
    except (IOError, OSError):
      logging.exception('failed to save state to %s', self._state_filename)

  def _recover(self):
    """Recovers state a saved file. Called by class constructor."""
    if not self._state_filename:
      return
    if not os.path.exists(self._state_filename):
      logging.warn('found no state file %s', self._state_filename)
      return
    try:
      with open(self._state_filename, 'rb') as f:
        data = json.load(f)
    except (IOError, OSError, ValueError):
      logging.exception('failed to load from %s', self._state_filename)
      return
    if 'ids' not in data:
      logging.warn('invalid state data: %s', data)
      return
    # No locking necessary. Called by constructor.
    for build_id in (data['ids'] or []):
      self._builds[int(build_id)] = _BuildDetails(build_id)
    logging.debug('loaded state with %d builds', len(self._builds))

  def _background_work(self):
    """Work executed by a daemon thread.

    Monitors changes to builds and CLs particularly when main CQ is no longer
    working with them and performs cancelation as necessary.
    """
    while not self._closed:
      with self._has_work_to_do:
        if self._closed:
          return
        work = self._work_to_do()
        if work.wait_seconds > 0:
          logging.debug('cancelator is waiting %.2f seconds', work.wait_seconds)
          self._has_work_to_do.wait(work.wait_seconds)
          continue
      # Do this outside the lock.
      self._forget_builds(work)  # forgetting now spares later work.
      self._refresh_cls(work)
      self._forget_builds(work)  # ditto.
      self._cancel_builds(work)
      self._refresh_builds(work)

      if self._test_work_iteration_done:
        # Only used during tests to signal to the test that one iteration of
        # work has been completed.
        with self._test_work_iteration_done:
          self._test_work_iteration_count += 1
          self._test_work_iteration_done.notify_all()

  def _work_to_do(self):
    """Decides what to do next in background thread.

    Must be called with the lock held.

    Returns instance of _Work.
    """
    work = _Work()
    work.wait_seconds = float(_REFRESH_INTERVAL.total_seconds())
    now = zulu.now()

    for cl_key, clb in self._cl_index.iteritems():
      t, wait_seconds = clb.triage(now)
      if t == _TriageAction.REFRESH:
        work.cls_to_refresh.append(cl_key)
      else:
        assert t == _TriageAction.WAIT, t
        work.wait_seconds = min(work.wait_seconds, wait_seconds)
      work.add_build_tasks_if_any(clb)

    for details in self._builds.itervalues():
      t, wait_seconds = details.triage(now)
      if t == _TriageAction.FORGET:
        work.builds_to_forget.add(details.build_id)
      elif t == _TriageAction.REFRESH:
        work.builds_to_refresh.add(details.build_id)
      else:
        assert t == _TriageAction.WAIT
        work.wait_seconds = min(work.wait_seconds, wait_seconds)

    if (work.builds_to_forget or work.builds_to_cancel or
        work.builds_to_refresh or work.cls_to_refresh):
      work.wait_seconds = 0
    return work

  def _refresh_cls(self, work):
    if not work.cls_to_refresh:
      return
    ok, errs = 0, 0
    for cl_key in work.cls_to_refresh:
      if self._closed:
        break
      hostname, number = cl_key
      ci, err = self._rpc_clients.code_review.get_change_details_cached(
          gerrit_util.IdentifiedChange(hostname, number),
          max_cache_age=_GERRIT_MAX_CACHE_STALENESS)
      if err:
        errs += 1
        continue  # will re-scan later.

      ok += 1
      with self._lock:
        if self._on_fresh_cls_locked({cl_key: ci}):
          # We may have to cancel some builds or forget entire CL.
          work.add_build_tasks_if_any(self._cl_index[cl_key])
    logging.debug('refreshed %d CLs, failed to refresh %d CLs', ok, errs)

  def _forget_builds(self, work):
    if not work.builds_to_forget:
      return
    with self._lock:
      cnt = self._unwatch_many_if_exist(work.builds_to_forget)
    logging.debug('purged %d old or no longer watched builds', cnt)

  def _cancel_builds(self, work):
    if not work.builds_to_cancel:
      return
    remaining = sorted(work.builds_to_cancel)
    logging.debug('Canceling %d builds: %s', len(remaining), remaining)
    ok, errs = 0, 0
    while remaining and not self._closed:
      cur_batch = remaining[:_BATCH_CANCEL_MAX_BUILDS]
      remaining = remaining[_BATCH_CANCEL_MAX_BUILDS:]

      err = self._rpc_clients.buildbucket.cancel_batch(cur_batch)
      if err:
        # If CQ can trigger builds, CQ can cancel the same builds.
        # So, in case failures, refresh these builds state first (they might be
        # already canceled or completed), and then retry if necessary in the
        # next iteration of _background_work.
        work.builds_to_refresh.update(cur_batch)
        errs += len(cur_batch)
        continue

      self._metric_canceled_builds.increment_by(len(cur_batch))
      ok += len(cur_batch)
      with self._lock:
        for build_id in cur_batch:
          self._unwatch_if_exists(build_id)
    logging.info('canceled %d builds, failed to cancel %d builds', ok, errs)

  def _refresh_builds(self, work):
    if not work.builds_to_refresh:
      return
    ok, errs = 0, 0
    for build_id in work.builds_to_refresh:
      if self._closed:
        break
      with self._lock:
        details = self._builds.get(build_id)
        if (details is None or
            details.triage(zulu.now())[0] != _TriageAction.REFRESH):
          # No need to refresh build which is no longer watched or has since
          # been refreshed due to buildbucket_util reporting builds searched by
          # tryjob verifiers to the cancelator.
          continue
      # TODO(tandrii): batch RPCs with BB V2.
      build, err = self._rpc_clients.buildbucket.get(build_id)
      if err:
        errs += 1
        continue  # will re-scan later.
      ok += 1
      self.on_known_build(build)
    logging.debug('refreshed %d builds, failed to get %d builds', ok, errs)


class _TriageAction(enum.Enum):
  FORGET = -1
  WAIT = 0
  REFRESH = 1


@attr.s(slots=True)
class _BuildDetails(object):
  """Stores latest known build details and when they were cached."""
  build_id = attr.ib(type=int, validator=attr.validators.instance_of(int))
  created_at = attr.ib(default=None)
  cls = attr.ib(factory=list)  # Each CL has {hostname, number, patchset} attrs.
  refreshed_at = attr.ib(factory=zulu.now)

  def maybe_update(self, build, attempt=None):
    """Updates details with potentially new information, if any.

    Particularly useful after CQ restart, when _BuildDetails has to be
    recovered based purely on build_id.
    """
    assert self.build_id == int(build['id']), (self.build_id, build)

    self.refreshed_at = zulu.now()

    if self.created_at is None:
      self.created_at = zulu.EPOCH + datetime.timedelta(microseconds=int(
          build['created_ts']))

    if not self.cls:
      if 'tags' in build:
        # Typical for post-CQ restart refreshing of builds given just their IDs.
        self.cls = tuple(sorted(filter(
            None, (_BuildsetCL.parse(tag) for tag in build['tags']))))
        if not self.cls:
          # This shouldn't happen, but even if it does, it'll be monitored
          # until the build completes and/or becomes too old, at which point
          # it'll be forgotten.
          logging.warn('build %d tags %s had no associatd Gerrit CLs',
                       self.build_id, build['tags'])
      elif attempt:
        self.cls = tuple(sorted(
            attempt.cls, key=lambda cl: (cl.hostname, cl.number)))

  def triage(self, now=None):
    """Returns tuple of (_TriageAction, wait time till next triage)."""
    if self.created_at is None:
      return _TriageAction.REFRESH, 0
    now = now or zulu.now()
    wait_to_forget = self.created_at + _TOO_OLD_TO_CARE_INTERVAL - now
    if wait_to_forget <= _ZERO_TIMEDELTA:
      return _TriageAction.FORGET, 0
    wait_to_refresh = self.refreshed_at + _REFRESH_INTERVAL - now
    if wait_to_refresh <= _ZERO_TIMEDELTA:
      return _TriageAction.REFRESH, 0
    return _TriageAction.WAIT, min(wait_to_forget,
                                   wait_to_refresh).total_seconds()


@attr.s(slots=True)
class _CLBuilds(object):
  """Stores builds and tracking metadata associated with a CL.

  Must only be mutated while holding Cancelator._lock.
  """
  # False means CL is abandoned or deleted (according to Gerrit).
  active = attr.ib(type=bool, default=True)

  # patchset -> set of builds associated with it.
  patchset_builds = attr.ib(factory=lambda: collections.defaultdict(set))

  # Earliest patchset that is equivalent (i.e. no code changes) to the latest
  # patchset.
  earliest_equivalent_patchset = attr.ib(default=1)

  # Timestamp when earliest_equivalent_patchset was refreshed.
  # Set to current time upon initialization.
  refreshed_at = attr.ib(factory=zulu.now)

  # Defines whether builds of associated with this CL may be canceled.
  # Possible values:
  #   None (default): insufficient information to make a judgement.
  #     CQ won't do any cancelation for associated builds, but will continue
  #     tracking these builds while procuring information.
  #   True: builds for stale patchsets may be canceled.
  #     Current CQ config applicable to this CL allows cancelation.
  #   False: even builds for stale patchsets can't be canceled.
  #     Either current CQ config doesn't allow cancelation, or
  #     this CL's latest patchset has "CQ-Do-Not-Cancel-Tryjobs: true" footer.
  #
  # State transition diagram:
  #      None +----> True
  #       +            +
  #       |            |
  #       +--> False <-+
  may_cancel = attr.ib(default=None)

  def add_build(self, cl, build_id, now):
    self.patchset_builds[cl.patchset].add(build_id)
    if not isinstance(cl, _BuildsetCL):
      # CL objects from an Attempt and Candidate objects contain
      # earliest_equivalent_patchset and description, but _BuildsetCL (extracted
      # from buildset tag) doesn't.
      self.earliest_equivalent_patchset = max(
          self.earliest_equivalent_patchset,
          cl.earliest_equivalent_patchset)
      if self.may_cancel is not False: # False value is final.
        self.may_cancel = not base.should_avoid_canceling_tryjobs(cl)
    self.refreshed_at = now

  def discard_build(self, patchset, build_id):
    s = self.patchset_builds.get(patchset)
    if s:
      s.discard(build_id)
      if not s:
        self.patchset_builds.pop(patchset)

  def update_active(self, gerrit_cl_status):
    """Sets self.active based on status reported by Gerrit.

    Returns True whether an update was done.
    """
    # TODO(tAndrii): consider canceling tryjobs for MERGED CLs, too.
    active = (gerrit_cl_status != gerrit_util.ChangeStatus.ABANDONED)
    if active == self.active:
      return False
    self.active = active
    return True

  def triage(self, now=None):
    """Returns tuple of (_TriageAction, wait time till next triage)."""
    if self.may_cancel is None:
      # Need to learn whether builds can be canceled ASAP.
      return _TriageAction.REFRESH, 0
    now = now or zulu.now()
    wait_to_refresh = self.refreshed_at + _REFRESH_INTERVAL - now
    if wait_to_refresh <= _ZERO_TIMEDELTA:
      return _TriageAction.REFRESH, 0
    return _TriageAction.WAIT, wait_to_refresh.total_seconds()


@attr.s(slots=True)
class _Work(object):
  # How many seconds to sleep before checking for work again.
  # If 0, implies that there are some non-empty work items below.
  # Else, it is >0 and implies that there is no work to be done yet.
  wait_seconds = attr.ib(default=_REFRESH_INTERVAL.total_seconds())

  cls_to_refresh = attr.ib(factory=list)    # {(hostname, number)}
  builds_to_forget = attr.ib(factory=set)   # {build_id}
  builds_to_cancel = attr.ib(factory=set)   # {build_id}
  builds_to_refresh= attr.ib(factory=set)   # {build_id}

  def add_build_tasks_if_any(self, cl_builds):
    """Adds build tasks based on CL state if any."""
    if cl_builds.may_cancel is True:
      # Find those ready for cancelation.
      for patchset, build_ids in cl_builds.patchset_builds.iteritems():
        if ((patchset < cl_builds.earliest_equivalent_patchset)
            or not cl_builds.active):
          self.builds_to_cancel.update(build_ids)

    elif cl_builds.may_cancel is False:
      for build_ids in cl_builds.patchset_builds.itervalues():
        self.builds_to_forget.update(build_ids)


@attr.s(frozen=True, slots=True, cmp=True)
class _BuildsetCL(object):
  hostname = attr.ib()
  number = attr.ib()
  patchset = attr.ib()

  # Gerrit CL buildset pattern. Example:
  # patch/gerrit/chromium-review.googlesource.com/677784/5
  _RE_BUILDSET_GERRIT = re.compile(r'^patch/gerrit/([^/]+)/(\d+)/(\d+)$')

  @classmethod
  def parse(cls, tag):
    if not tag.startswith('buildset:'):
      return None
    m = cls._RE_BUILDSET_GERRIT.match(tag[len('buildset:'):])
    if not m:
      return None
    return cls(
        hostname=m.group(1),
        number=int(m.group(2)),
        patchset=int(m.group(3)))


def _iter_cls_of(attempts_or_candidates):
  return itertools.chain.from_iterable(x.cls for x in attempts_or_candidates)
