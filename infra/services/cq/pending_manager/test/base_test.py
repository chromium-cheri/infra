#!/usr/bin/env python
# Copyright (c) 2012 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Unit tests for pending_manager.base."""

import datetime
import itertools
import logging
import threading
import unittest

import attr
import mock
from google.protobuf import duration_pb2

from infra_libs import ts_mon

from infra_internal.services.cq import tryjob_cancelator
from infra_internal.services.cq import service_util
from infra_internal.services.cq import zulu
from infra_internal.services.cq.pb import cq_pb2
from infra_internal.services.cq.pending_manager import base
from infra_internal.services.cq.test import mocks
from infra_internal.services.cq.test import test_utils
from infra_internal.services.cq.verification import base as vbase
from infra_internal.services.cq.verification import fake


# Fixed specific time, against which tests are written.
_epoch = zulu.utc(2017, 12, 24)


def _remove_consecutive_dups(sequence):
  return [v for v, _ in itertools.groupby(sequence)]


def _make_base_cl(**override_default):
  kws = dict(
      hostname='example.com',
      number=123,
      patchset=2,
      earliest_equivalent_patchset=1,
      project=mocks.PROJECT_NAME,
      target_ref='refs/tar/get',
      description='Description',
      triggered_at=zulu.EPOCH,
      dry_run=False,
      triggered_by='triggerer@example.com',
      owner='owner@example.com',
      is_private=False,
      filenames=('a.txt',),
      dependencies=(),
  )
  kws.update(override_default)
  return base.CL(**kws)


class TestCandidate(unittest.TestCase):
  def test_basic(self):
    c = base.Candidate(
        cls=(
          _make_base_cl(hostname='example.com', number=123),
        ),
        config_group=cq_pb2.ConfigGroup())
    self.assertEqual(repr(c), 'Candidate(example.com/123)')

  def test_most_recently_triggered_first(self):
    c = base.Candidate(
        cls=(
          _make_base_cl(hostname='example.com', number=1, triggered_at=_epoch),
          _make_base_cl(hostname='example.com', number=2, triggered_at=_epoch),
        ),
        config_group=cq_pb2.ConfigGroup())
    self.assertEqual(str(c), 'Candidate(example.com/1, example.com/2)')

    later = _epoch + datetime.timedelta(minutes=1)
    c = base.Candidate(
        cls=(
          _make_base_cl(hostname='example.com', number=11, triggered_at=_epoch),
          _make_base_cl(hostname='example.com', number=22, triggered_at=later),
        ),
        config_group=cq_pb2.ConfigGroup())
    self.assertEqual(str(c), 'Candidate(example.com/22, example.com/11)')


class TestAttempt(unittest.TestCase):
  def test_attempt_should_not_change_failed_without_verifier(self):
    attempt = base.Attempt((mocks.CLMock.default(),), cq_pb2.ConfigGroup())
    expected = {'failed_key': 'disappointed_value'}
    attempt.failed_data = expected.copy()
    attempt.set_failed_verification(None, None)
    self.assertEquals(expected, attempt.failed_data)

  def test_repr(self):
    attempt = base.Attempt((mocks.CLMock.default(),), cq_pb2.ConfigGroup())
    self.assertEqual(repr(attempt), 'Attempt(x-review.example.com/123)')
    self.assertEqual(str(attempt), repr(attempt))

  def test_locations(self):
    xCL = attr.evolve(
        mocks.CLMock.default(), hostname='x.example.com',
        filenames=('a/b.py', 'z.py'),
        triggered_at=mocks.gen_dt_after(10))
    yCL = attr.evolve(
        mocks.CLMock.default(), hostname='y.example.com',
        filenames=('README.md',),
        triggered_at=mocks.gen_dt_after(20))
    attempt = base.Attempt((yCL, xCL), cq_pb2.ConfigGroup())
    self.assertEqual(list(attempt.locations), [
      'https://y.example.com/cq_test/+/README.md',
      'https://x.example.com/cq_test/+/a/b.py',
      'https://x.example.com/cq_test/+/z.py',
    ])

  def test_sorted_cls(self):
    xCL = attr.evolve(
        mocks.CLMock.default(), hostname='x.example.com',
        triggered_at=mocks.gen_dt_after(10))
    yCL = attr.evolve(
        mocks.CLMock.default(), hostname='y.example.com',
        triggered_at=mocks.gen_dt_after(20))
    xy = base.Attempt((xCL, yCL), cq_pb2.ConfigGroup())
    # most recently triggered CL defines attempt start.
    self.assertEqual(xy.attempt_start, mocks.gen_dt_after(20))
    self.assertEqual(xy.cls, (yCL, xCL))

    yx = base.Attempt((yCL, xCL), cq_pb2.ConfigGroup())
    self.assertEqual(xy.cls, yx.cls)
    self.assertEqual(xy.attempt_start, yx.attempt_start)

  def test_incremental_verify_abandons_early(self):
    a = base.Attempt((mocks.CLMock.default(),), cq_pb2.ConfigGroup())
    v1 = fake.FakeVerifier('1', eventual_state=vbase.VerifierState.FAILED)
    v2 = fake.FakeVerifier('2', eventual_state=vbase.VerifierState.FAILED)
    a.add_verification('1', v1)
    a.add_verification('2', v2)
    a.incremental_verify()
    self.assertEqual(a.get_state(), vbase.VerifierState.FAILED)
    self.assertEqual(a.get_error_message(), v1.error_message)
    self.assertEqual(v1.state, vbase.VerifierState.FAILED)
    self.assertEqual(v2.state, vbase.VerifierState.UNTRUSTED_PROCESSING)


class TestCommitterThread(mocks.TestCase):

  def setUp(self):
    super(TestCommitterThread, self).setUp()
    ts_mon.reset_for_unittest()
    self.ready_cls = base.ReadyToCommitCLs()
    self.attempt = self.make_attempt()
    self.committer_thread = None
    # Left keeps track of not yet processed (successfully or not) attempt
    # objects by CommitterThread.
    self.left = set()
    self.left_lock = threading.RLock()

  def make_attempt(self, number=1):
    a = mocks.AttemptMock(number)
    v = fake.FakeVerifier('fake', vbase.VerifierState.SUCCEEDED)
    a.add_verification('fake', v)
    a.incremental_verify()
    self.assertEqual(a.get_state(), vbase.VerifierState.SUCCEEDED)
    return a

  def make_committer_thread(
      self,
      final_state=base.AttemptCommitState.COMMITTED,
      failed_reason=None,
      raise_on_commit=None,
      **submit_opts):

    def commit_patch(attempt):
      # Record attempt as processed regardless of exception.
      with self.left_lock:
        self.left.remove(attempt)
        if isinstance(raise_on_commit, Exception):
          raise raise_on_commit  # pylint: disable=raising-bad-type
        attempt.set_committed_state(final_state, error_message=failed_reason)

    self.committer_thread = base.CommitterThread(
        ready_cls=self.ready_cls,
        commit_patch=commit_patch,
        status_app=self.status_app,
        submit_options=cq_pb2.SubmitOptions(**submit_opts))

  def tearDown(self):
    if self.committer_thread:
      # Close thread just in case of test failures. 2nd close is noop, so it
      # doesn't hurt.
      self.committer_thread.close()
    super(TestCommitterThread, self).tearDown()

  def _pop_status_updates(self):
    return [packet.to_dict().get('fields', {}).get('action')
            for packet in self.status_app.pop_packets()]

  def _assert_commits_counter(self, successes=None, failures=None):
    metric = self.committer_thread.commits_counter
    self.assertEqual(successes, metric.get({'status': 'success'}))
    self.assertEqual(failures, metric.get({'status': 'failure'}))

  def _process_and_close(self):
    i = 0
    while True:
      self.committer_thread.notify()
      with self.left_lock:
        # Get lock since commits may have happened after "while self.left"
        # check.
        if not self.left:
          logging.debug('left is empty. No more waiting.')
          break
        logging.debug('still waiting on %d changes: %s',
                      len(self.left), ' '.join(map(str, self.left)))
        if not self.committer_thread._thread.is_alive():
          raise AssertionError(
              'committer thread stopped with %d left changes' % len(self.left))
      with self.committer_thread._testing_loop_start_notifier:
        self.committer_thread._testing_loop_start_notifier.wait(0.001)
      i += 1
      if i > 1000:
        # Tests must not run >1 second, most likely something is wrong,
        # so terminate now to help developer.
        raise AssertionError('test ran for too long')
    return self.committer_thread.close()

  def test_commit_success(self):
    self.left.add(self.attempt)
    self.ready_cls.add(self.attempt)
    self.make_committer_thread(final_state=base.AttemptCommitState.COMMITTED)
    self._process_and_close()
    self.assertEqual(self._pop_status_updates(), [
      'patch_committing',
      'patch_committed',
    ])
    self._assert_commits_counter(successes=1)

  def test_commit_success_with_custom_submit_options(self):
    self.left.add(self.attempt)
    self.ready_cls.add(self.attempt)
    self.make_committer_thread(final_state=base.AttemptCommitState.COMMITTED,
        max_burst=2, burst_delay=duration_pb2.Duration(seconds=2))
    self._process_and_close()
    self.assertEqual(self.attempt.get_committed_state(),
                     base.AttemptCommitState.COMMITTED)

  def test_commit_unexpected_error(self):
    self.left.add(self.attempt)
    self.ready_cls.add(self.attempt)
    self.make_committer_thread(raise_on_commit=Exception())
    self._process_and_close()
    self.assertEqual(self.attempt.get_committed_state(),
                     base.AttemptCommitState.QUEUED)
    # Committer thread may try several times before we stop, but still
    # transiently fail every time.
    updates = self._pop_status_updates()
    self.assertEqual(set(['patch_committing']), set(updates))
    self._assert_commits_counter(failures=len(updates))

  def test_commit_transient_lack_of_result(self):
    self.left.add(self.attempt)
    self.ready_cls.add(self.attempt)
    self.make_committer_thread(final_state=base.AttemptCommitState.QUEUED)
    self._process_and_close()
    # Committer thread may try several times before we stop.
    updates = self._pop_status_updates()
    self.assertEqual(set(['patch_committing']), set(updates))
    # Transient failure is still a failure metric-wise.
    self._assert_commits_counter(failures=len(updates))

  def test_commit_fatal_failure(self):
    self.left.add(self.attempt)
    self.ready_cls.add(self.attempt)
    self.make_committer_thread(
        final_state=base.AttemptCommitState.FAILED,
        failed_reason='bad patch')
    self._process_and_close()
    # Once in FAILED state, it'll never be retried, so exactly 1
    # patch_committing update.
    self.assertEqual(self._pop_status_updates(), ['patch_committing'])
    self._assert_commits_counter(failures=1)

  @mock.patch('infra_internal.services.cq.pending_manager.base.CommitterThread.'
              '_now')
  def test_throttling(self, now_mock):
    # Prepare 3 CLs.
    self.left = set(self.make_attempt(i) for i in xrange(3))
    for p in self.left:
      self.ready_cls.add(p)
    # With max_burst of 2 and burst_delay=2s, the last CL will need to wait 2
    # seconds after first one lands. So, emulate progression of time in
    # now_mock, s.t., first two CLs land at time=0 and last CL should land by
    # time=2.
    now_mock.side_effect = iter([0] * 10 + [1] * 10 + [2] * 10 + [3] * 10)
    self.make_committer_thread(
        max_burst=2, burst_delay=duration_pb2.Duration(seconds=2))
    self._process_and_close()
    self.assertEqual(self.committer_thread._commit_timestamps, [2])
    self.assertEqual(_remove_consecutive_dups(self._pop_status_updates()), [
      'patch_committing',
      'patch_committed',  # end of first CL.
      'patch_committing',
      'patch_committed',  # end of second CL.

      'patch_throttled',  # possibly several times

      'patch_committing',
      'patch_committed',  # end of third CL.
    ])
    self._assert_commits_counter(successes=3)

  @mock.patch('infra_internal.services.cq.pending_manager.base.CommitterThread.'
              '_now')
  def test_no_throttling(self, now_mock):
    # Prepare 3 CLs.
    self.left = set(self.make_attempt(i) for i in xrange(3))
    for p in self.left:
      self.ready_cls.add(p)
    now_mock.side_effect = iter([0] * 10 + [1] * 10 + [2] * 10 + [3] * 10)
    self.make_committer_thread(max_burst=0)
    self._process_and_close()
    self.assertEqual(self.committer_thread._now(), 0)
    # _commit_timestamps shouldn't record any information.
    self.assertEqual(self.committer_thread._commit_timestamps, [])
    self.assertEqual(
        self._pop_status_updates(),
        ['patch_committing', 'patch_committed'] * 3)


class BasicCandidate(base.Candidate):
  def __init__(
      self, number,
      triggered_at=_epoch,
      config_group=cq_pb2.ConfigGroup(),
      hostname=mocks.HOSTNAME):
    super(BasicCandidate, self).__init__(
        cls=(
          _make_base_cl(
              hostname=hostname,
              number=number,
              triggered_at=triggered_at),
        ),
        config_group=config_group)

  def is_updated(self, attempt):
    return self.triggered_at != attempt.attempt_start


class BasicPC(base.PendingManager):
  """Simplest implementation of PendingManager.

  Only implements required abstract methods of PendingManager.
  """
  def __init__(self, with_committer_thread=False, **kwargs):
    kwargs.setdefault('tryjob_cancelator', tryjob_cancelator.Cancelator.fake(
        mocks.PROJECT_CONFIG))
    super(BasicPC, self).__init__(**kwargs)
    if not with_committer_thread:
      self._committer_thread.close()

  def _commit_patch(self, attempt):
    raise NotImplementedError()  # not used in tests.

  def _start_verification(self, candidate):
    attempt = mocks.AttemptMock(
        hostname=candidate.cls[0].hostname,
        number=candidate.cls[0].number,
        triggered_at=candidate.triggered_at,
        config_group=candidate.config_group)
    latency = datetime.timedelta(seconds=10)
    return attempt, [latency], None

  def _get_candidates(self):
    return []

  def _on_cancel(self, attempt, message):
    logging.debug('_on_cancel %s %s', attempt, message)


class TestPendingManager(mocks.TestCase):
  def setUp(self):
    super(TestPendingManager, self).setUp()
    ts_mon.reset_for_unittest()
    self._pc = None

  def tearDown(self):
    if self._pc and self._pc._committer_thread:
      self._pc.close()
    super(TestPendingManager, self).tearDown()

  def _make_pc(
      self, augment_textpb=None, augment_verifiers=None,
      revision='rev_of_cfg', with_committer_thread=False):
    self._pc = BasicPC(
        config=test_utils.basic_config(
            augment_textpb=augment_textpb,
            augment_verifiers=augment_verifiers,
            revision=revision,
            project='infra'),
        rpc_clients=service_util.RPCClients(self.status_app, None, None, None),
        with_committer_thread=with_committer_thread)
    # For convenience in tests, test that 'cq_start' action has been emitted now
    # and consume it right now.
    self.assertEqual(self.status_app.pop_actions(), ['cq_start'])
    return self._pc

  def test_create_close(self):
    pc = self._make_pc(with_committer_thread=True)
    self.assertEqual(len(pc._active_attempts), 0)
    self.assertEqual(len(pc._ready_attempts), 0)
    pc.close()

  def test_add_candidate(self):
    """Tests converting candidate to Pending and initiation of CQ attempt."""
    pc = self._make_pc(augment_verifiers='''
        tryjob {
          builders { name: "*/foo/bar" }
          retry_config { single_quota: 233 }
        }
        cqlinter {}
        tree_status { url: "https://chromium-status.appspot.com/" }
    ''')
    candidate = BasicCandidate(
        123, triggered_at=_epoch, config_group=pc._config.config_groups[0])
    pc._add_candidate(candidate)
    self.assertEqual(len(pc._active_attempts), 1)
    self.assertEqual(len(pc._ready_attempts), 0)
    self.assertEqual(self.status_app.pop_actions(), ['patch_start'])

    attempt = pc._active_attempts.get(candidate.unique_attempt_key)
    self.assertEqual(sorted(attempt._verifications), [
      'cqlinter_verifier',
      'gerrit_cq_ability',
      'tree status',
      'try job',
    ])
    # Ensure config actually had an effect:
    self.assertEqual(
        attempt.get_verification('try job')._config.retry_config.single_quota,
        233)

  def test_add_candidate_noop_if_draining(self):
    pc = self._make_pc('''
        draining_start_time: "2017-12-23T15:47:58Z"
    ''')
    allowed = BasicCandidate(123, triggered_at=zulu.utc(2017, 12, 23))
    drained = BasicCandidate(125, triggered_at=zulu.utc(2017, 12, 24))
    pc._add_candidate(allowed)
    pc._add_candidate(drained)
    # Only 1 was added.
    self.assertEqual(len(pc._active_attempts), 1)
    attempt = pc._active_attempts.iterate()[0]
    self.assertEqual(attempt.unique_attempt_key, allowed.unique_attempt_key)

  @mock.patch.object(base.PendingManager, 'failed_get_candidates_metric',
                     autospec=True)
  def test_look_for_candidates_with_errors(self, metric_mock):
    pc = self._make_pc()
    with mock.patch.object(pc, '_get_candidates', autospec=True) as gc_mock:
      gc_mock.return_value = (None, 'error')
      self.assertEqual(pc.look_for_new_attempts(), 'error')
      self.assertEqual(pc._prior_get_candidate_failures, 1)
      metric_mock.set.assert_called_with(1)

      self.assertEqual(pc.look_for_new_attempts(), 'error')
      self.assertEqual(pc._prior_get_candidate_failures, 2)
      metric_mock.set.assert_called_with(2)

      gc_mock.return_value = ([], None)  # no candidates, but also no error.
      self.assertIsNone(pc.look_for_new_attempts())
      self.assertEqual(pc._prior_get_candidate_failures, 0)
      metric_mock.set.assert_called_with(0)

  def test_look_for_candidates(self):
    pc = self._make_pc()
    cs = {i: BasicCandidate(i, triggered_at=_epoch) for i in [11, 12, 13]}
    with mock.patch.object(
        pc, '_get_candidates', autospec=None, return_value=(cs.values(), None)):
      self.assertIsNone(pc.look_for_new_attempts())
    self.assertEqual(self.status_app.pop_actions(), ['patch_start'] * 3)
    self.assertEqual(len(pc._active_attempts), 3)

    with mock.patch.object(
        pc, '_get_candidates', autospec=None, return_value=([
          cs[11], # same as before
          # 12th, but with new triggered time.
          BasicCandidate(
              12, triggered_at=_epoch + datetime.timedelta(seconds=5)),
          # 13 is gone.
          BasicCandidate(14, triggered_at=_epoch),
        ], None)):
      self.assertIsNone(pc.look_for_new_attempts())
    self.assertEqual(len(pc._active_attempts), 3)
    self.assertEqual(self.status_app.pop_actions(), [
        # stop 12th
        'patch_failed',
        'patch_stop',
        # stop 13th
        'patch_failed',
        'patch_stop',  # 13th
        # start 12th + 14th.
        'patch_start',
        'patch_start',
    ])
    return self.get_events_for_expectations()

  def test_look_for_candidates_multi_hosts(self):
    pc = self._make_pc()
    cx1 = BasicCandidate(number=1, hostname='x-review.example.com')
    cx2 = BasicCandidate(number=2, hostname='x-review.example.com')
    cy1 = BasicCandidate(number=1, hostname='y-review.example.com')
    with mock.patch.object(
        pc, '_get_candidates', autospec=None,
        return_value=([cx1,cx2,cy1], None)):
      self.assertIsNone(pc.look_for_new_attempts())
    self.assertEqual(self.status_app.pop_actions(), ['patch_start'] * 3)
    self.assertEqual(len(pc._active_attempts), 3)
    return self.get_events_for_expectations()

  def test_look_for_candidates_early_abort_cant_start_verification(self):
    pc = self._make_pc()
    with mock.patch.object(
        pc, '_get_candidates', autospec=None,
        return_value=([BasicCandidate(11, _epoch)], None)):
      with mock.patch.object(
          pc, '_start_verification', autospec=True,
          return_value=(None, None, 'error')):
        self.assertIsNone(pc.look_for_new_attempts())
    self.assertEqual(len(pc._active_attempts), 0)
    self.assertEqual(self.status_app.pop_actions(), [])

  def test_verify_attempts_incrementally(self):
    exp_states = {
      11: vbase.VerifierState.SUCCEEDED,
      22: vbase.VerifierState.FAILED,
      33: vbase.VerifierState.UNTRUSTED_PROCESSING,
    }
    candidates = {}
    pc = self._make_pc()
    # Add candidates to _active_attempts CL.
    for i, eventual_state in exp_states.iteritems():
      cg = cq_pb2.ConfigGroup()
      cg.verifiers.fake.name = 'fake-verifier'
      cg.verifiers.fake.eventual_state = eventual_state.name
      candidates[i] = BasicCandidate(number=i, config_group=cg)
      pc._add_candidate(candidates[i])
      # Each starts ih PROCESSING state.
      attempt = pc._active_attempts.get(candidates[i].unique_attempt_key)
      self.assertEqual(attempt.get_state(),
                       vbase.VerifierState.UNTRUSTED_PROCESSING)

    # Now incrementally process all of them.
    self.assertEqual(len(pc._active_attempts), 3)
    pc.verify_attempts_incrementally()
    self.assertEqual(len(pc._active_attempts), 3)
    # Check final states match what fake verifier was configured with.
    for a in pc._active_attempts.iterate():
      self.assertEqual(a.get_state(), exp_states[a.cls[0].number])

  @mock.patch('infra_internal.services.cq.alerts.SendAlert', autospec=True)
  def test_verify_attempts_incrementally_alerting(self, send_alert_mock):
    pc = self._make_pc()
    config_group = cq_pb2.ConfigGroup()
    config_group.verifiers.fake.name = 'fake-verifier'
    config_group.verifiers.fake.eventual_state = 'SUCCEEDED'
    c11 = BasicCandidate(11, config_group=config_group)
    c22 = BasicCandidate(22, config_group=config_group)
    pc._add_candidate(c11)
    pc._add_candidate(c22)
    p11 = pc._active_attempts.get(c11.unique_attempt_key)
    p22 = pc._active_attempts.get(c22.unique_attempt_key)
    class Exc(Exception):
      pass
    with mock.patch.object(p11, 'incremental_verify', side_effect=Exc('oops')):
      pc.verify_attempts_incrementally()
    # p11 state shouldn't have changed, but alert must have been sent.
    self.assertEqual(p11.get_state(), vbase.VerifierState.UNTRUSTED_PROCESSING)
    self.assertEqual(send_alert_mock.call_count, 1)
    # p22 should have been verified regardless of first CL failure.
    self.assertEqual(p22.get_state(), vbase.VerifierState.SUCCEEDED)

  def _scan_results_setup(self, verifier_state):
    config_group = cq_pb2.ConfigGroup()
    config_group.verifiers.fake.name = 'fake-verifier'
    config_group.verifiers.fake.eventual_state = verifier_state
    candidate = BasicCandidate(number=1, config_group=config_group)
    pc = self._make_pc(with_committer_thread=True)
    pc._add_candidate(candidate)
    self.assertEqual(len(pc._active_attempts), 1)
    attempt = pc._active_attempts.iterate()[0]
    attempt.incremental_verify()
    # _ready_attempts is only populated by scan_results(), which wasn't called
    # yet.
    self.assertEqual(len(pc._ready_attempts), 0)
    return pc, attempt

  def test_scan_results_not_ready(self):
    pc, attempt = self._scan_results_setup('UNTRUSTED_PROCESSING')
    self.assertEqual(
        attempt.get_state(), vbase.VerifierState.UNTRUSTED_PROCESSING)
    pc.scan_results()
    self.assertEqual(len(pc._ready_attempts), 0)

  def test_scan_results_fail_aborts_attempt(self):
    pc, attempt = self._scan_results_setup('FAILED')
    self.assertEqual(attempt.get_state(), vbase.VerifierState.FAILED)
    with mock.patch.object(pc, '_on_cancel', autospec=True) as on_cancel_mock:
      pc.scan_results()
    self.assertEqual(len(pc._active_attempts), 0)
    self.assertEqual(len(pc._ready_attempts), 0)
    self.assertTrue(attempt.has_sent_issue_metrics())
    on_cancel_mock.assert_called_once_with(attempt, 'fake error message')

  def test_scan_results_on_succeeded(self):
    pc, attempt = self._scan_results_setup('SUCCEEDED')
    self.assertEqual(attempt.get_state(), vbase.VerifierState.SUCCEEDED)
    pc.scan_results()
    self.assertEqual(len(pc._ready_attempts), 1)

  def test_scan_results_fail_after_succeeded(self):
    pc, attempt = self._scan_results_setup('SUCCEEDED')
    self.assertEqual(attempt.get_state(), vbase.VerifierState.SUCCEEDED)
    pc.scan_results()
    self.assertEqual(len(pc._ready_attempts), 1)
    attempt.get_verification('fake-verifier')._set_state(
        vbase.VerifierState.FAILED, error_message='Code-Review+1 removed')
    self.assertEqual(attempt.get_state(), vbase.VerifierState.FAILED)
    pc.scan_results()
    self.assertEqual(len(pc._ready_attempts), 0)

  def test_scan_results_exception_after_succeeded(self):
    pc, attempt = self._scan_results_setup('SUCCEEDED')
    self.assertEqual(attempt.get_state(), vbase.VerifierState.SUCCEEDED)
    pc.scan_results()
    self.assertEqual(len(pc._ready_attempts), 1)
    with mock.patch.object(pc, '_is_ready_to_commit', side_effect=[
        Exception('likely transient')]):
      pc.scan_results()
    self.assertEqual(len(pc._ready_attempts), 0)

  def test_attempt_is_stale(self):
    pc = self._make_pc()
    candidate = BasicCandidate(number=1, triggered_at=_epoch)
    pc._add_candidate(candidate)
    attempt = pc._active_attempts.iterate()[0]
    with mock.patch.object(zulu, 'now', return_value=attempt.attempt_start + (
        datetime.timedelta(hours=23))):
       self.assertFalse(pc._is_attempt_stale(attempt))
    with mock.patch.object(zulu, 'now', return_value=attempt.attempt_start + (
        datetime.timedelta(hours=25))):
      self.assertTrue(pc._is_attempt_stale(attempt))


class Test_AttemptsMap(unittest.TestCase):
  class AttemptsMap(base._AttemptsMap):
    _length_metric = ts_mon.GaugeMetric(
        'test/attempts/map/length',
        'Number of attempts being processed',
        None)

  def test_basic(self):
    s = self.AttemptsMap()
    x123 = mocks.AttemptMock(123)
    s.add(x123)
    self.assertIn(x123, s)
    self.assertEquals(s.iterate(), [x123])
    self.assertEquals(x123, s.get(x123.unique_attempt_key))
    self.assertEquals(len(s), 1)
    s.remove(x123)
    self.assertEquals(len(s), 0)
    self.assertNotIn(x123, s)

  def test_types(self):
    s = self.AttemptsMap()
    cand = BasicCandidate(123, triggered_at=zulu.now())
    key = (mocks.HOSTNAME, 123)
    with self.assertRaises(AssertionError):
      s.add(cand)
    with self.assertRaises(AssertionError):
      s.remove(key)

  def test_get_and_contains(self):
    s = self.AttemptsMap()
    x123 = mocks.AttemptMock(number=123)
    same = mocks.AttemptMock(number=123)
    self.assertNotIn(x123, s)
    self.assertNotIn(same, s)

    s.add(x123)
    self.assertIn(x123, s)
    self.assertNotIn(same, s)
    self.assertIs(x123, s.get(same.unique_attempt_key))
