# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Unit tests for tryjob_cancelator.py."""

import datetime
import logging
import threading
import unittest

import attr
import mock
import shutil

from testing_support import trial_dir

from infra_internal.services.cq import buildbucket_util
from infra_internal.services.cq import gerrit_util
from infra_internal.services.cq import service_util
from infra_internal.services.cq import tryjob_cancelator
from infra_internal.services.cq.test import gerrit_fakes
from infra_internal.services.cq.test import test_utils
from infra_internal.services.cq.test import mocks
from infra_internal.services.cq import zulu
from infra_internal.services.cq.pb import cq_pb2


class CancelatorPersistenceTest(trial_dir.TestCase):
  def setUp(self):
    super(CancelatorPersistenceTest, self).setUp()
    self._attempt = _singular_attempt()
    mock.patch.object(
        tryjob_cancelator.Cancelator, '_metric_active_builds',
        autospec=True).start()

  def tearDown(self):
    mock.patch.stopall()
    super(CancelatorPersistenceTest, self).tearDown()

  def test_persistence_disabled(self):
    c = tryjob_cancelator.Cancelator(config=None, work_dir=None)
    c.on_known_build(_mk_build(123), self._attempt)
    self.assertEqual([123], c.get_active_build_ids())
    self.assertIn(123, c._builds)
    c.close()
    c = tryjob_cancelator.Cancelator(config=None, work_dir=None)
    self.assertEqual(c._builds, {})

  def test_persistence_noop(self):
    c = tryjob_cancelator.Cancelator(mocks.PROJECT_CONFIG_CANCEL_TRYJOBS,
                                     work_dir=self.root_dir)
    self.assertEqual(c._builds, {})
    c.close()
    c = tryjob_cancelator.Cancelator(mocks.PROJECT_CONFIG_CANCEL_TRYJOBS,
                                     work_dir=self.root_dir)
    self.assertEqual(c._builds, {})

  def test_persistence(self):
    config = test_utils.basic_config(project='example')
    c = tryjob_cancelator.Cancelator(config, work_dir=self.root_dir)
    c._metric_active_builds.set.assert_called_once_with(0)
    c.on_known_build(_mk_build(123), self._attempt)
    c.on_known_build(_mk_build(456), self._attempt)
    c.on_known_build(_mk_build(456), self._attempt)    # intentional dup.
    c._metric_active_builds.set.assert_called_with(2)  # still just 2 builds.
    self.assertEqual(sorted(c.get_active_build_ids()), [123, 456])
    c.close()

    c = tryjob_cancelator.Cancelator(config, work_dir=self.root_dir)
    c._metric_active_builds.set.assert_called_with(2)
    self.assertEqual(sorted(c.get_active_build_ids()), [123, 456])
    c.close()

    other_config = test_utils.basic_config(project='other')
    c = tryjob_cancelator.Cancelator(other_config, work_dir=self.root_dir)
    self.assertEqual(c._builds, {})

    shutil.rmtree(self.root_dir)
    c = tryjob_cancelator.Cancelator(config, work_dir=self.root_dir)
    self.assertEqual(c._builds, {})

  def test_persistence_handle_write_errors(self):
    c = tryjob_cancelator.Cancelator(mocks.PROJECT_CONFIG_CANCEL_TRYJOBS,
                                     work_dir=self.root_dir)
    c.on_known_build(_mk_build(123), self._attempt)
    # Delete work_dir s.t. modifies files in it fails.
    shutil.rmtree(self.root_dir)
    with self.assertRaises(IOError):
      open(c._state_filename)
    c.close()  # but close() call shouldn't raise.

  def test_persistence_handle_read_errors(self):
    c = tryjob_cancelator.Cancelator(mocks.PROJECT_CONFIG_CANCEL_TRYJOBS,
                                     work_dir=self.root_dir)
    c.on_known_build(_mk_build(123), self._attempt)
    c.close()

    with open(c._state_filename, 'w') as f:
      f.write('corrupted')
    c = tryjob_cancelator.Cancelator(mocks.PROJECT_CONFIG_CANCEL_TRYJOBS,
                                     work_dir=self.root_dir)
    c.close()
    self.assertEqual(c._builds, {})

    with open(c._state_filename, 'w') as f:
      f.write('{"json": "but still corrupted"}')
    c = tryjob_cancelator.Cancelator(mocks.PROJECT_CONFIG_CANCEL_TRYJOBS,
                                     work_dir=self.root_dir)
    c.close()
    self.assertEqual(c._builds, {})


class CancelatorTest(unittest.TestCase):

  def test_should_watch_opt_in(self):
    c = tryjob_cancelator.Cancelator.fake(mocks.PROJECT_CONFIG_CANCEL_TRYJOBS)
    self.assertEqual(
        cq_pb2.YES,
        mocks.CANCEL_TRYJOB_CONFIG_GROUP.verifiers.tryjob.cancel_stale_tryjobs)
    c.on_known_build(
        _mk_build(123),
        _singular_attempt(config_group=mocks.CANCEL_TRYJOB_CONFIG_GROUP))

  def test_should_watch_default_is_no(self):
    c = tryjob_cancelator.Cancelator.fake(mocks.PROJECT_CONFIG)
    self.assertEqual(
        cq_pb2.UNSET, mocks.CONFIG_GROUP.verifiers.tryjob.cancel_stale_tryjobs)
    c.on_known_build(
        _mk_build(123), _singular_attempt(config_group=mocks.CONFIG_GROUP))
    self.assertEqual(c.get_active_build_ids(), [])

  def test_should_watch_opt_out(self):
    c = tryjob_cancelator.Cancelator.fake(mocks.PROJECT_CONFIG)
    cg = cq_pb2.ConfigGroup()
    cg.verifiers.tryjob.cancel_stale_tryjobs = cq_pb2.NO
    c.on_known_build(_mk_build(123), _singular_attempt(config_group=cg))
    self.assertEqual(c.get_active_build_ids(), [])

  def test_should_watch_cl_opt_out(self):
    c = tryjob_cancelator.Cancelator.fake(mocks.PROJECT_CONFIG_CANCEL_TRYJOBS)
    a1 = _singular_attempt(1, description='Blah')
    a2 = _singular_attempt(2, description='T\n\nCQ-Do-Not-Cancel-Tryjobs: true')
    c.on_known_build(_mk_build(11), a1)
    c.on_known_build(_mk_build(22), a2)
    self.assertEqual(c.get_active_build_ids(), [11])

  def test_start_close(self):
    c = tryjob_cancelator.Cancelator.fake(mocks.PROJECT_CONFIG_CANCEL_TRYJOBS)
    c.start(service_util.RPCClients())
    c.close()
    self.assertFalse(c._thread.is_alive())

  @mock.patch.object(zulu, 'now')
  def test_on_known_build(self, now_mock):
    build = _mk_build(123, created_at=mocks.gen_dt_after(3600))
    attempt = _singular_attempt(66, patchset=7)
    now_mock.return_value = mocks.gen_dt_after(5555)

    c = tryjob_cancelator.Cancelator.fake(mocks.PROJECT_CONFIG_CANCEL_TRYJOBS)
    c.on_known_build(build, attempt)

    self.assertEqual(c._builds[123], tryjob_cancelator._BuildDetails(
        build_id=123, created_at=mocks.gen_dt_after(3600), cls=attempt.cls,
        refreshed_at=mocks.gen_dt_after(5555)))
    self.assertEqual(c._cl_index, {
      (mocks.HOSTNAME, 66): tryjob_cancelator._CLBuilds(
          earliest_equivalent_patchset=7,
          refreshed_at=now_mock.return_value,
          may_cancel=True,
          patchset_builds={7: {123}}),
    })

  def test_on_known_build_post_restart(self):
    build = _mk_build(123, created_at=mocks.gen_dt_after(3600))
    attempt = _singular_attempt(66)

    c = tryjob_cancelator.Cancelator.fake(mocks.PROJECT_CONFIG_CANCEL_TRYJOBS)
    # Simulate CQ restart, whereby cancelator only remembers build ID.
    c._builds[123] = tryjob_cancelator._BuildDetails(123)
    # but at some point CQ gets results from buildbucket_util callback.
    with mock.patch.object(zulu, 'now', return_value=mocks.gen_dt_after(5555)):
      c.on_known_build(build, attempt)
    self.assertEqual(c._builds[123], tryjob_cancelator._BuildDetails(
        build_id=123,
        created_at=mocks.gen_dt_after(3600),
        cls=attempt.cls,
        refreshed_at=mocks.gen_dt_after(5555)))
    self.assertEqual(c._cl_index.keys(), [(mocks.HOSTNAME, 66)])

  def test_on_known_build_add_remove(self):
    attempt = _singular_attempt(66)
    c = tryjob_cancelator.Cancelator.fake(mocks.PROJECT_CONFIG_CANCEL_TRYJOBS)
    c.on_known_build(_mk_build(123), attempt)
    c.on_known_build(_mk_build(123, status='COMPLETED'), attempt)
    self.assertEqual(c._builds, {})
    self.assertEqual(c._cl_index, {})

    c.on_known_build(_mk_build(123, status='COMPLETED'), attempt)
    self.assertEqual(c._builds, {})

  def test_on_active_attempts_avoids_background_refreshing(self):
    a3x = _multi_attempt(33, 34)
    a5x = _multi_attempt(54, 55)
    a7x = _multi_attempt(77, 78, 79)
    c = tryjob_cancelator.Cancelator.fake(mocks.PROJECT_CONFIG_CANCEL_TRYJOBS)
    t_added = mocks.gen_dt_after(3600)
    with mock.patch.object(zulu, 'now', return_value=t_added):
      # a3x has no builds.
      c.on_known_build(_mk_build(125), a5x)
      c.on_known_build(_mk_build(127), a7x)
    self.assertEqual(_cl_numbers_by_refreshed_at(c), {
      t_added: [54, 55, 77, 78, 79],
    })

    # Within _REFRESH_INTERVAL since, calling on_active_attempts should prevent
    # the need to update CLs.
    t_active = t_added + tryjob_cancelator._REFRESH_INTERVAL / 2
    with mock.patch.object(zulu, 'now', return_value=t_active):
      c.on_active_attempts([a3x, a5x])
    self.assertEqual(_cl_numbers_by_refreshed_at(c), {
      t_added: [77, 78, 79],
      t_active: [54, 55],
    })

  def test_on_active_attempts_shortly_after_restart(self):
    cl = tryjob_cancelator._BuildsetCL(mocks.HOSTNAME, number=3, patchset=1)

    # Post-restart, Cancelator only knows about buld_id = 123.
    c = tryjob_cancelator.Cancelator.fake(mocks.PROJECT_CONFIG_CANCEL_TRYJOBS)
    c._builds[123] = tryjob_cancelator._BuildDetails(123)
    # Its background thread then queries Buildbucket and finds out it's related
    # to cl33.
    c._builds[123].cls = (cl,)
    c._add_to_cl_index(123, (cl,))
    self.assertIsNone(c._cl_index[(mocks.HOSTNAME, 3)].may_cancel)
    # But before background thread has a chance to query Gerrit to fetch cl33
    # details, CQ's main thread may actually be working on cl33 already.
    attempt = _singular_attempt(hostname=mocks.HOSTNAME, number=3, patchset=1)
    c.on_active_attempts([attempt])
    self.assertEqual(c.get_active_build_ids(), [123])
    self.assertTrue(c._cl_index[(mocks.HOSTNAME, 3)].may_cancel)

  def test_on_attempts_update(self):
    a3x = _multi_attempt(33, 34)
    a44 = _singular_attempt(44, patchset=1)
    a55 = _singular_attempt(55, patchset=1)

    c = tryjob_cancelator.Cancelator.fake(mocks.PROJECT_CONFIG_CANCEL_TRYJOBS)
    t_added = mocks.gen_dt_after(3600)
    with mock.patch.object(zulu, 'now', return_value=t_added):
      c.on_known_build(_mk_build(123), a3x)
      c.on_known_build(_mk_build(124), a44)
      c.on_known_build(_mk_build(125), a55)
    self.assertEqual(_cl_numbers_by_refreshed_at(c), {
      t_added: [33, 34, 44, 55],
    })

    t_later = t_added + datetime.timedelta(minutes=1)
    with mock.patch.object(zulu, 'now', return_value=t_later):
      # Simulates 44 no longer being CQ-ed.
      # 55 having new CQ-ed PS#2, replacing PS#1 and making its tryjobs
      # no longer useful.
      c55 = _singular_candidate(55, patchset=2, earliest_equivalent_patchset=2)
      # 66 is just newly CQ-ed CL w/o any builds yet.
      c66 = _singular_candidate(66, patchset=1)
      c.on_attempts_update(attempts_to_abort=[a44, a55],
                           candidates_to_start=[c55, c66])
    self.assertEqual(_cl_numbers_by_refreshed_at(c), {
      t_added:                                       [33, 34],  # No change.
      t_later - tryjob_cancelator._REFRESH_INTERVAL: [44],  # Refresh ASAP.
      t_later:                                       [55],  # New PS.
    })
    # New patchset must be recorded, s.t. background worker starts cancelation,
    # as necessary.
    self.assertEqual(
        c._cl_index[(mocks.HOSTNAME, 55)].earliest_equivalent_patchset,
        2)

  def test_on_attempts_update_shortly_after_restart(self):
    cl = tryjob_cancelator._BuildsetCL(mocks.HOSTNAME, number=3, patchset=1)

    # Post-restart, Cancelator only knows about buld_id = 123.
    c = tryjob_cancelator.Cancelator.fake(mocks.PROJECT_CONFIG_CANCEL_TRYJOBS)
    c._builds[123] = tryjob_cancelator._BuildDetails(123)
    # Its background thread then queries Buildbucket and finds out it's related
    # to cl33.
    c._builds[123].cls = (cl,)
    c._add_to_cl_index(123, (cl,))
    self.assertIsNone(c._cl_index[(mocks.HOSTNAME, 3)].may_cancel)
    # But before background thread has a chance to query Gerrit to fetch cl33
    # details, CQ's main thread may finally fetch cl33 as a candidate.
    cand = _singular_candidate(hostname=mocks.HOSTNAME, number=3, patchset=1)
    c.on_attempts_update(attempts_to_abort=[], candidates_to_start=[cand])
    self.assertEqual(c.get_active_build_ids(), [123])
    self.assertTrue(c._cl_index[(mocks.HOSTNAME, 3)].may_cancel)

  def test_triage_cl_builds(self):
    t = mocks.gen_dt_after
    clb = tryjob_cancelator._CLBuilds(refreshed_at=t(0), may_cancel=None)
    self.assertEqual(clb.triage(t(0) + tryjob_cancelator._REFRESH_INTERVAL), (
      tryjob_cancelator._TriageAction.REFRESH,
      0))

    clb.may_cancel = True
    self.assertEqual(clb.triage(t(0)), (
      tryjob_cancelator._TriageAction.WAIT,
      tryjob_cancelator._REFRESH_INTERVAL.total_seconds()))

    self.assertEqual(clb.triage(t(10)), (
      tryjob_cancelator._TriageAction.WAIT,
      tryjob_cancelator._REFRESH_INTERVAL.total_seconds() - 10))

    self.assertEqual(clb.triage(t(0) + tryjob_cancelator._REFRESH_INTERVAL), (
      tryjob_cancelator._TriageAction.REFRESH,
      0))

  def test_triage_build_details(self):
    t = mocks.gen_dt_after
    # Typical post-restart case, when CQ only remembers build_id.
    lacking = tryjob_cancelator._BuildDetails(build_id=123)
    self.assertEqual(lacking.triage(t(0)), (
      tryjob_cancelator._TriageAction.REFRESH,
      0))

    # Right after a refresh.
    d = tryjob_cancelator._BuildDetails(
        build_id=123, refreshed_at=t(0), created_at=t(0),
        cls=_singular_attempt(44).cls)
    self.assertEqual(d.triage(t(0)), (
      tryjob_cancelator._TriageAction.WAIT,
      tryjob_cancelator._REFRESH_INTERVAL.total_seconds()))

    # 10 seconds after last refresh.
    self.assertEqual(d.triage(t(10)), (
      tryjob_cancelator._TriageAction.WAIT,
      tryjob_cancelator._REFRESH_INTERVAL.total_seconds() - 10))

    # Exactly refresh interval after last refresh.
    self.assertEqual(d.triage(t(0) + tryjob_cancelator._REFRESH_INTERVAL), (
      tryjob_cancelator._TriageAction.REFRESH,
      0))

    # Build became too old too care.
    t_too_old = t(0) + tryjob_cancelator._TOO_OLD_TO_CARE_INTERVAL
    self.assertEqual(d.triage(t_too_old), (
      tryjob_cancelator._TriageAction.FORGET,
      0))

    # After last refresh right before getting old, wait only till becoming old,
    # not next refresh (which won't happen anyway).
    d.refreshed_at = t_too_old - datetime.timedelta(seconds=2)
    t_almost_too_old = t_too_old - datetime.timedelta(seconds=1)
    self.assertEqual(d.triage(t_almost_too_old), (
      tryjob_cancelator._TriageAction.WAIT,
      1.0))


class CancelatorWorkerTest(unittest.TestCase):
  """Tests logic executed by the background thread of Cancelator.

  Each test is wrapped with failsafe closer which should unblock the main
  thread assuming it's waiting on the _has_work_to_do Condition. This prevents
  most failing tests from being deadlocked, which is particularly useful during
  development.
  """
  def setUp(self):
    self.bb_mock = mock.Mock(buildbucket_util.Buildbucket, autospec=True)
    self.gerrit_mock = mock.Mock(gerrit_util.Gerrit, autospec=True)
    self.c = tryjob_cancelator.Cancelator.fake(
        mocks.PROJECT_CONFIG_CANCEL_TRYJOBS)
    self.c._rpc_clients = service_util.RPCClients(
        buildbucket=self.bb_mock,
        code_review=self.gerrit_mock)

    self.failsafe_called = threading.Event()

    def failsafe():
      # If this is called, test should fail.
      logging.error('test ran for too long, failsafe unblocker kicks in')
      self.failsafe_called.set()
      # Best effort attempt to ensure background thread unblocks ASAP.
      cv = self.c._has_work_to_do
      logging.error('acquiring lock/cv...')
      with cv:
        logging.error('acquired lock/cv')
        self.c.close()
        self.c._has_work_to_do = None

    self.failsafe_closer = threading.Timer(5.0, failsafe)
    self.failsafe_closer.start()

  def tearDown(self):
    # If failsafe() wasn't called, ensure it won't be, since test finished
    # in reasonable time (whether with success or failure doesn't matter).
    # Otherwise, this is a noop.
    self.failsafe_closer.cancel()
    if self.failsafe_called.is_set():
      raise Exception('Failsafe was called, but shouldn\'t have been')

  def close_after(self, work_iterations):
    """Schedules self.c.close() after given work iterations."""
    def waiter():
      while True:
        with self.c._test_work_iteration_done:
          if self.c._test_work_iteration_count >= work_iterations:
            break
          logging.debug('waiting for %d iterations (done %d)',
                        work_iterations, self.c._test_work_iteration_count)
          if self.c._closed:
            return
          self.c._test_work_iteration_done.wait(0.1)
      self.c.close()

    t = threading.Thread(target=waiter)
    t.daemon = True
    t.start()

  def test_background_work_noop(self):
    t = threading.Timer(0.001, self.c.close)
    t.start()
    self.c._background_work()
    # It should have been the local timer which unblocked _background_work(),
    # not the failsafe_closer one.
    self.assertTrue(t.finished.is_set())
    self.assertFalse(self.failsafe_closer.finished.is_set())

  def test_background_work_smoke_test(self):
    # Tests work performed which has all the items.
    a33 = _singular_attempt(33, patchset=1)
    t_added = mocks.gen_dt_after(600)
    with mock.patch.object(zulu, 'now', return_value=t_added):
      self.c.on_known_build(_mk_build(111), a33)
      self.c.on_known_build(_mk_build(444), a33)
      self.c.on_known_build(_mk_build(999), a33)

    called_already = []
    def work_to_do_mock():
      if not called_already:
        called_already.append(1)
        return tryjob_cancelator._Work(
            wait_seconds=0,
            cls_to_refresh=set([(mocks.HOSTNAME, 33)]),
            builds_to_forget={111},
            builds_to_cancel={444},
            builds_to_refresh={999},
        )
      # The second call schedules async close ASAP (it can't be done sync,
      # because this call is done by background thread, making a deadlock).
      t = threading.Timer(0.0, self.c.close)
      t.start()
      # ... and puts background thread to sleep till closing finally happens.
      return tryjob_cancelator._Work(wait_seconds=10)

    t_work = t_added + tryjob_cancelator._REFRESH_INTERVAL
    with mock.patch.object(self.c, '_work_to_do', autospec=True,
                           side_effect=work_to_do_mock):
      with mock.patch.object(zulu, 'now', return_value=t_work):
        self.gerrit_mock.get_change_details_cached.return_value = (
          gerrit_fakes.change_info(33, patchset=2,
                                   earliest_equivalent_patchset=1),
          None)
        self.bb_mock.cancel_batch.return_value = None
        self.bb_mock.get.return_value = (_mk_build(999), None)
        self.c._background_work()

    self.gerrit_mock.get_change_details_cached.assert_called_once_with(
        gerrit_util.IdentifiedChange(mocks.HOSTNAME, 33),
        max_cache_age=tryjob_cancelator._GERRIT_MAX_CACHE_STALENESS)
    self.bb_mock.cancel_batch.assert_called_once_with([444])
    self.bb_mock.get.assert_called_once_with(999)

    self.assertEqual([999], self.c.get_active_build_ids())
    clb33 = self.c._cl_index[(mocks.HOSTNAME, 33)]
    self.assertEqual(clb33.earliest_equivalent_patchset, 1)
    self.assertEqual(clb33.refreshed_at, t_work)
    self.assertEqual(clb33.patchset_builds[1], {999})

  def test_work_to_do(self):
    a1 = _singular_attempt(1)
    a1_6 = _singular_attempt(1, patchset=6, earliest_equivalent_patchset=6)
    a2 = _singular_attempt(2)
    a3 = _singular_attempt(3)

    with mock.patch.object(zulu, 'now', return_value=mocks.gen_dt_after(0)):
      self.c.on_known_build(_mk_build(11), a1)
      self.c.on_known_build(_mk_build(22), a2)
      work = self.c._work_to_do()
      self.assertEqual(work.wait_seconds,
                       tryjob_cancelator._REFRESH_INTERVAL.total_seconds())

    # After half of _REFRESH_INTERVAL has passed, time to sleep before refresh
    # should be half of it, too.
    with mock.patch.object(zulu, 'now', return_value=mocks.gen_dt_after(
        tryjob_cancelator._REFRESH_INTERVAL.total_seconds()/2)):
      work = self.c._work_to_do()
      self.assertEqual(work.wait_seconds,
                       tryjob_cancelator._REFRESH_INTERVAL.total_seconds()/2)

    # 1 hour later.
    with mock.patch.object(zulu, 'now', return_value=mocks.gen_dt_after(3600)):
      self.c.on_known_build(_mk_build(16), a1_6)
      self.c.on_known_build(_mk_build(33), a3)
      work = self.c._work_to_do()
      self.assertEqual(work.cls_to_refresh, [(mocks.HOSTNAME, 2)])
      self.assertEqual(work.builds_to_cancel, {11})
      self.assertEqual(work.wait_seconds, 0)

    # (1 hour + _REFRESH_INTERVAL) later.
    with mock.patch.object(zulu, 'now', return_value=mocks.gen_dt_after(
        3600 + tryjob_cancelator._REFRESH_INTERVAL.total_seconds())):
      work = self.c._work_to_do()
      self.assertEqual(sorted(work.cls_to_refresh),
                       [(mocks.HOSTNAME, i) for i in [1, 2, 3]])
      self.assertEqual(work.builds_to_cancel, {11})
      self.assertEqual(work.wait_seconds, 0)

    # (1 hour + _TOO_OLD_TO_CARE_INTERVAL) later.
    with mock.patch.object(zulu, 'now', return_value=mocks.gen_dt_after(
        3600 + tryjob_cancelator._TOO_OLD_TO_CARE_INTERVAL.total_seconds())):
      work = self.c._work_to_do()
      # All tracked builds are too old to care.
      self.assertEqual(work.builds_to_forget,
                       set(self.c.get_active_build_ids()))
      self.assertEqual(work.wait_seconds, 0)

  def test_refresh_cls_no_updates(self):
    attempt = _singular_attempt(2)
    cl = attempt.cls[0]
    self.c.on_known_build(_mk_build(1), attempt)

    work = tryjob_cancelator._Work(cls_to_refresh=[(mocks.HOSTNAME, 2)])
    self.gerrit_mock.get_change_details_cached.return_value = (
        cl.change_info, None)  # Pretend no updates since.
    with mock.patch.object(zulu, 'now', return_value=mocks.gen_dt_after(3600)):
      self.c._refresh_cls(work)
    self.assertEqual(self.c._cl_index[(mocks.HOSTNAME, 2)].refreshed_at,
                     mocks.gen_dt_after(3600))
    self.assertEqual(len(work.builds_to_cancel), 0)

    # Next loop iteration, CL doesn't need refreshing.
    with mock.patch.object(zulu, 'now', return_value=mocks.gen_dt_after(3600)):
      next_iteration_work = self.c._work_to_do()
    self.assertEqual(len(next_iteration_work.cls_to_refresh), 0)

  def test_refresh_cls_cl_deleted(self):
    attempt = _singular_attempt(2)
    self.c.on_known_build(_mk_build(111), attempt)

    work = tryjob_cancelator._Work(cls_to_refresh=[(mocks.HOSTNAME, 2)])
    self.gerrit_mock.get_change_details_cached.return_value = (
        None, None)  # Pretend CL has been deleted.
    with mock.patch.object(zulu, 'now', return_value=mocks.gen_dt_after(3600)):
      self.c._refresh_cls(work)
    self.assertEqual(self.c._cl_index[(mocks.HOSTNAME, 2)].refreshed_at,
                     mocks.gen_dt_after(3600))
    self.assertEqual(work.builds_to_cancel, {111})

  def test_refresh_cls_cl_abandoned(self):
    attempt = _singular_attempt(2)
    cl = attempt.cls[0]
    self.c.on_known_build(_mk_build(111), attempt)

    work = tryjob_cancelator._Work(cls_to_refresh=[(mocks.HOSTNAME, 2)])
    self.gerrit_mock.get_change_details_cached.return_value = (
        attr.evolve(cl.change_info, status=gerrit_util.ChangeStatus.ABANDONED),
        None)
    with mock.patch.object(zulu, 'now', return_value=mocks.gen_dt_after(3600)):
      self.c._refresh_cls(work)
    self.assertEqual(self.c._cl_index[(mocks.HOSTNAME, 2)].refreshed_at,
                     mocks.gen_dt_after(3600))
    self.assertEqual(work.builds_to_cancel, {111})

  def test_refresh_cls_cl_abandoned_and_restored(self):
    attempt = _singular_attempt(2)
    cl = attempt.cls[0]
    self.c.on_known_build(_mk_build(111), attempt)
    # Simulate previously deleted or abandoned CL.
    self.c._cl_index[(mocks.HOSTNAME, 2)].active = False
    # Gerrit now reports CL is restored.
    self.gerrit_mock.get_change_details_cached.return_value = (
        attr.evolve(cl.change_info, status=gerrit_util.ChangeStatus.NEW), None)
    work = tryjob_cancelator._Work(cls_to_refresh=[(mocks.HOSTNAME, 2)])
    with mock.patch.object(zulu, 'now', return_value=mocks.gen_dt_after(3600)):
      self.c._refresh_cls(work)
    self.assertTrue(self.c._cl_index[(mocks.HOSTNAME, 2)].active)
    self.assertEqual(work.builds_to_cancel, set())

  def test_refresh_cls_new_patchset(self):
    self.c.on_known_build(_mk_build(111), _singular_attempt(8, patchset=1))
    self.c.on_known_build(_mk_build(222), _singular_attempt(9, patchset=1))

    updated_cls = {
      8: gerrit_fakes.change_info(8, patchset=4,
                                  earliest_equivalent_patchset=2),
      9: gerrit_fakes.change_info(9, patchset=3,
                                  earliest_equivalent_patchset=1),
    }
    self.gerrit_mock.get_change_details_cached = lambda cl, **_: (
        updated_cls.pop(cl.number), None)

    work = tryjob_cancelator._Work(cls_to_refresh=[
      (mocks.HOSTNAME, 8),
      (mocks.HOSTNAME, 9),
    ])
    self.c._refresh_cls(work)
    self.assertEqual(
        self.c._cl_index[(mocks.HOSTNAME, 8)].earliest_equivalent_patchset, 2)
    self.assertEqual(work.builds_to_cancel, {111})

  @mock.patch.object(tryjob_cancelator, '_BATCH_CANCEL_MAX_BUILDS', 3)
  def test_cancel_builds(self):
    attempt = _singular_attempt()
    build_ids = [1, 2, 3, 4, 5]
    for i in build_ids:
      self.c.on_known_build(_mk_build(i), attempt)

    work = tryjob_cancelator._Work(builds_to_cancel=self.c._builds.copy())
    self.bb_mock.cancel_batch.return_value = None  # successful cancelation.
    with mock.patch.object(tryjob_cancelator.Cancelator,
                           '_metric_canceled_builds',
                           autospec=True) as metric_mock:
      self.c._cancel_builds(work)

    self.assertEqual(self.c.get_active_build_ids(), [])
    self.assertEqual(2, self.bb_mock.cancel_batch.call_count)
    self.bb_mock.cancel_batch.assert_has_calls([
      mock.call([1, 2, 3]),
      mock.call([4, 5]),
    ])
    metric_mock.increment_by.assert_has_calls([mock.call(3), mock.call(2)])

  @mock.patch.object(tryjob_cancelator, '_BATCH_CANCEL_MAX_BUILDS', 3)
  def test_cancel_builds_with_errors_forward_them_for_refresh(self):
    attempt = _singular_attempt()
    build_ids = [1, 2, 3, 4, 5]
    for i in build_ids:
      self.c.on_known_build(_mk_build(i), attempt)

    work = tryjob_cancelator._Work(builds_to_cancel=self.c._builds.copy())
    self.bb_mock.cancel_batch.side_effect = [
      'transient blurp', # First call fails.
      None,              # Second call succeeds.
    ]
    self.c._cancel_builds(work)

    self.bb_mock.cancel_batch.assert_has_calls([
      mock.call([1, 2, 3]),
      mock.call([4, 5]),
    ])
    self.assertEqual({1, 2, 3}, work.builds_to_refresh)
    self.assertEqual([1, 2, 3], sorted(self.c.get_active_build_ids()))

  def test_post_restart(self):
    # On restart, Cancelator only knows IDs of builds.
    self.c._builds = {i: tryjob_cancelator._BuildDetails(i) for i in (1, 2, 3)}

    # Prepare state of builds in mocked Buildbucket.
    tags = [
      'buildset:patch/gerrit/x-review.example.com/33/3',
      'buildset:patch/gerrit/x-review.example.com/44/4',
    ]
    long_time_ago = mocks.gen_dt_after(0)
    now = long_time_ago + tryjob_cancelator._TOO_OLD_TO_CARE_INTERVAL
    recent = now - datetime.timedelta(minutes=1)
    builds = {b['id']: b for b in [
      _mk_build(1, status='STARTED', tags=tags, created_at=long_time_ago),
      _mk_build(2, status='COMPLETED', tags=tags, created_at=recent),
      _mk_build(3, status='STARTED', tags=tags, created_at=recent),
    ]}
    self.bb_mock.get.side_effect = lambda build_id: (builds.pop(build_id), None)

    # After bb data is fetched, CL data will be fetched.
    self.gerrit_mock.get_change_details_cached.side_effect = lambda cid, **_: (
        gerrit_fakes.change_info(
            cid.number,
            patchset=4,
            earliest_equivalent_patchset=3),
        None)

    self.close_after(work_iterations=2)
    with mock.patch.object(zulu, 'now', return_value=now):
      self.c._background_work()

    self.assertEqual([3], self.c.get_active_build_ids())
    self.assertEqual(self.c._builds[3].refreshed_at, now)
    self.assertEqual(self.c._builds[3].cls, (
      tryjob_cancelator._BuildsetCL('x-review.example.com', 33, 3),
      tryjob_cancelator._BuildsetCL('x-review.example.com', 44, 4),
    ))
    self.assertEqual(sorted(self.c._cl_index), [
      ('x-review.example.com', 33),
      ('x-review.example.com', 44),
    ])
    self.bb_mock.cancel_batch.assert_not_called()

  def test_post_restart_config_opts_out_of_cancelation(self):
    # On restart, Cancelator only knows IDs of builds.
    self.c._builds = {1: tryjob_cancelator._BuildDetails(1)}

    # Prepare state of builds in mocked Buildbucket.
    created_at = mocks.gen_dt_after(3600)
    now = mocks.gen_dt_after(7200)
    self.bb_mock.get.return_value = (
        _mk_build(1, created_at=created_at, tags=[
            'buildset:patch/gerrit/x-review.example.com/44/4']),
        None)

    # After bb data is fetched, CL data will be fetched.
    self.gerrit_mock.get_change_details_cached.return_value = (
        gerrit_fakes.change_info(
            44, patchset=5, project='no-cancelation'),
        None)

    self.close_after(work_iterations=2)
    with mock.patch.object(zulu, 'now', return_value=now):
      self.c._background_work()

    self.assertEqual([], self.c.get_active_build_ids())
    self.assertEqual(len(self.c._cl_index), 0)
    self.bb_mock.cancel_batch.assert_not_called()

  def test_post_restart_cl_opt_out_of_cancelation(self):
    # On restart, Cancelator only knows IDs of builds.
    self.c._builds = {1: tryjob_cancelator._BuildDetails(1)}

    # Prepare state of builds in mocked Buildbucket.
    created_at = mocks.gen_dt_after(3600)
    now = mocks.gen_dt_after(7200)
    self.bb_mock.get.return_value = (
        _mk_build(1, created_at=created_at, tags=[
            'buildset:patch/gerrit/x-review.example.com/44/4']),
        None)

    # After bb data is fetched, CL data will be fetched.
    self.gerrit_mock.get_change_details_cached.return_value = (
        gerrit_fakes.change_info(
            44, patchset=5, description='T\n\nCQ-Do-Not-Cancel-Tryjobs: true'),
        None)

    self.close_after(work_iterations=2)
    with mock.patch.object(zulu, 'now', return_value=now):
      self.c._background_work()

    self.assertEqual([], self.c.get_active_build_ids())
    self.assertEqual(len(self.c._cl_index), 0)
    self.bb_mock.cancel_batch.assert_not_called()

  def test_forget_builds(self):
    self.c.on_known_build(
        _mk_build(123, created_at=mocks.gen_dt_after(0)),
        _singular_attempt(44, hostname=mocks.HOSTNAME))
    self.assertEqual(list(self.c._builds), [123])
    self.assertEqual(list(self.c._cl_index), [(mocks.HOSTNAME, 44)])

    # _TOO_OLD_TO_CARE_INTERVAL + 1s later.
    with mock.patch.object(zulu, 'now', return_value=mocks.gen_dt_after(
        1 + tryjob_cancelator._TOO_OLD_TO_CARE_INTERVAL.total_seconds())):
      self.c._forget_builds(self.c._work_to_do())
    self.assertEqual(self.c._builds, {})
    self.assertEqual(self.c._cl_index, {})

  def test_refresh_builds_cooperates_with_refresh_interval(self):
    # Build is triggered by CQ and shortly afterwards is recorded by cancelator.
    created_at = mocks.gen_dt_after(3600)
    build = _mk_build(123, created_at=created_at)
    now = created_at + datetime.timedelta(seconds=1)
    with mock.patch.object(zulu, 'now', return_value=now):
      self.c.on_known_build(build, _singular_attempt(44))
    # Half-refresh-interval later, no work to do.
    now += tryjob_cancelator._REFRESH_INTERVAL/2
    with mock.patch.object(zulu, 'now', return_value=now):
      work = self.c._work_to_do()
      self.assertEqual(work.builds_to_refresh, set())

    # Another half-refresh-interval later.
    now += tryjob_cancelator._REFRESH_INTERVAL/2
    with mock.patch.object(zulu, 'now', return_value=now):
      work = self.c._work_to_do()
      self.assertEqual(work.builds_to_refresh, {123})
      # Suppose nothing changed.
      self.bb_mock.get.return_value = (_mk_build(123), None)
      self.c._refresh_builds(work)

    # Next time, background worker has nothing to do.
    now += datetime.timedelta(seconds=1)
    with mock.patch.object(zulu, 'now', return_value=now):
      work = self.c._work_to_do()
      self.assertEqual(work.builds_to_refresh, set())

  def test_refresh_builds_noops_if_build_is_no_longer_watched(self):
    a44 = _singular_attempt(44)
    t_long_ago = mocks.gen_dt_after(1000)
    with mock.patch.object(zulu, 'now', return_value=t_long_ago):
      self.c.on_known_build(_mk_build(111), a44)
      self.c.on_known_build(_mk_build(222), a44)
      self.c.on_known_build(_mk_build(333), a44)

    t_later = t_long_ago + tryjob_cancelator._REFRESH_INTERVAL
    with mock.patch.object(zulu, 'now', return_value=t_later):
      # Later, tryjob_cancelator needs to check on builds.
      work = tryjob_cancelator._Work(builds_to_refresh={111, 222, 333})
      # Concurrently, tryjob verifier for this CL fetches the build as part of a
      # search, then notices one of the builds has already completed...
      self.c.on_known_build(_mk_build(111, status='COMPLETED'), a44)
      # while the other's still running,
      self.c.on_known_build(_mk_build(222), a44)
      # leaving 2 builds still worth monitoring,
      self.assertEqual(sorted(self.c.get_active_build_ids()), [222, 333])
      # but only one due for refresh by background thread.
      self.bb_mock.get.return_value = (_mk_build(333), None)
      self.c._refresh_builds(work)
      self.bb_mock.get.assert_called_once_with(333)


def _mk_build(bid, created_at=None, status='STARTED', tags=None):
  build = {
    'id': bid,
    'created_ts': _dt_to_bb(created_at or mocks.gen_dt_after(delta_sec=10)),
    'status': status,
  }
  if tags:
    build['tags'] = tags
  return build


def _dt_to_bb(dt):
  return str(int((dt - zulu.EPOCH).total_seconds() * 1e6))


def _singular_candidate(*args, **kwargs):
  kwargs.setdefault('config_group', mocks.CANCEL_TRYJOB_CONFIG_GROUP)
  return gerrit_fakes.singular_candidate(*args, **kwargs)


def _singular_attempt(*args, **kwargs):
  kwargs.setdefault('config_group', mocks.CANCEL_TRYJOB_CONFIG_GROUP)
  return gerrit_fakes.singular_attempt(*args, **kwargs)


def _multi_attempt(*numbers, **kwargs):
  kwargs.setdefault('config_group', mocks.CANCEL_TRYJOB_CONFIG_GROUP)
  return gerrit_fakes.attempt([gerrit_fakes.cqed(n, **kwargs) for n in numbers])


def _cl_numbers_by_refreshed_at(cancelator):
  r = {}
  for (_, number), clb in cancelator._cl_index.iteritems():
    r.setdefault(clb.refreshed_at, []).append(number)
  for v in r.itervalues():
    v.sort()
  return r
