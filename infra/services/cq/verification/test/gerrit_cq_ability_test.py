# Copyright (c) 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import collections
import re
import textwrap
import unittest

import attr
import mock
from google.protobuf import text_format

from infra_internal.services.cq import cria_cache
from infra_internal.services.cq import gerrit_util
from infra_internal.services.cq import service_util
from infra_internal.services.cq.pb import cq_pb2
from infra_internal.services.cq.test import cros_migration_test
from infra_internal.services.cq.test import gerrit_fakes
from infra_internal.services.cq.test import mocks
from infra_internal.services.cq.verification import base
from infra_internal.services.cq.verification import gerrit_cq_ability


def _make_config(text_proto):
  ret = cq_pb2.Verifiers.GerritCQAbility()
  text_format.Merge(text_proto, ret)
  return ret


class GerritCQAbilityBasicTests(unittest.TestCase):
  def setUp(self):
    self._attempt = gerrit_fakes.singular_attempt(number=23)

  def test_create_from_config(self):
    config = _make_config('committer_list: "committers"\n'
                          'dry_run_access_list: "dry-runners"')
    v = gerrit_cq_ability.GerritCQAbilityVerifier.from_config(
        config,
        rpc_clients=service_util.RPCClients(),
        attempt=self._attempt)
    self.assertEqual(v._committer_lists, ['committers'])
    self.assertEqual(v._dry_run_access_lists, ['dry-runners'])

  def test_propagate_rpc_error(self):
    gerrit = mock.Mock(gerrit_util.Gerrit, autospec=True)
    cria_fake = cria_cache.Fake()
    v = gerrit_cq_ability.GerritCQAbilityVerifier(
        self._attempt,
        ['committers'], ['dry-runners'],
        caching_cria_proxy=cria_fake,
        gerrit=gerrit)

    cria_fake.inject_rpc_failures(Exception('oops'), count=2)
    with self.assertRaises(gerrit_cq_ability._RPCError):
      v._is_committer('any@example.com')
    with self.assertRaises(gerrit_cq_ability._RPCError):
      v._is_dry_runner('any@example.com')

    with mock.patch.object(gerrit, 'get_change_details_cached', autospec=True,
                           return_value=(None, 'error')):
      with self.assertRaises(gerrit_cq_ability._RPCError):
        v._load_freshest_if_negative(self._attempt.cls[0], check=lambda _: True)

  def test_membership_rpcs(self):
    cria_fake = cria_cache.Fake({
      'committers': [],
      'other-committers': ['other@example.com'],
      'dry-runners': ['dry@example.com']})
    v = gerrit_cq_ability.GerritCQAbilityVerifier(
        self._attempt, ['committers', 'other-committers'], ['dry-runners'],
        caching_cria_proxy=cria_fake, gerrit=None)
    self.assertFalse(v._is_committer('dry@example.com'))
    self.assertTrue(v._is_committer('other@example.com'))
    self.assertTrue(v._is_dry_runner('dry@example.com'))

    cria_fake.inject_rpc_failures(Exception('must not be raised'))
    v._dry_run_access_lists = []
    self.assertFalse(v._is_dry_runner('dry@example.com'))

  def test_check_on_freshest_if_negative_one_rpc(self):
    gerrit = mock.Mock(gerrit_util.Gerrit, autospec=True)
    v = gerrit_cq_ability.GerritCQAbilityVerifier(
        self._attempt, [], [], gerrit=gerrit, caching_cria_proxy=None)
    dep = self._attempt.cls[0].change_info

    gerrit.get_change_details_cached.return_value = ({'r': True}, None)
    res = v._load_freshest_if_negative(dep, lambda c: c['r'])
    self.assertEqual(res, {'r': True})
    gerrit.get_change_details_cached.assert_called_once_with(
        dep, max_cache_age=mock.ANY)

  def test_check_on_freshest_if_negative_extra_rpc(self):
    gerrit = mock.Mock(gerrit_util.Gerrit, autospec=True)
    v = gerrit_cq_ability.GerritCQAbilityVerifier(
        self._attempt, [], [], gerrit=gerrit, caching_cria_proxy=None)
    dep = self._attempt.cls[0].change_info
    gerrit.get_change_details_cached.return_value = ({'r': False}, None)
    gerrit.get_change_details_ignore_cache.return_value = ({'r': True}, None)
    fresh = v._load_freshest_if_negative(dep, lambda c: c['r'])
    self.assertEqual(fresh, {'r': True})
    gerrit.get_change_details_ignore_cache.assert_called_once_with(dep)

    gerrit.get_change_details_ignore_cache.return_value = ({'r': False}, None)
    fresh = v._load_freshest_if_negative(dep, lambda c: c['r'])
    self.assertEqual(fresh, {'r': False})

    gerrit.get_change_details_ignore_cache.return_value = (None, 'error')
    with self.assertRaises(gerrit_cq_ability._RPCError):
      v._load_freshest_if_negative(dep, lambda c: c['r'])

  def test_check_approval(self):
    gerrit = mock.Mock(gerrit_util.Gerrit, autospec=True)
    v = gerrit_cq_ability.GerritCQAbilityVerifier(
        self._attempt, [], [], gerrit=gerrit, caching_cria_proxy=None)

    gerrit.get_change_details_cached.return_value = (None, 'error')
    with self.assertRaises(gerrit_cq_ability._RPCError):
      v._check_approval(self._attempt.cls[0].change_info)

    cl = self._attempt.cls[0]
    no = gerrit_fakes.change_info(status='NEW')
    yes = gerrit_fakes.change_info(status='MERGED')

    gerrit.get_change_details_cached.return_value = (yes, None)
    self.assertEqual(v._check_approval(cl.change_info), (yes, True))

    gerrit.get_change_details_cached.return_value = (no, None)
    gerrit.get_change_details_ignore_cache.return_value = (no, None)
    self.assertTrue(v._check_approval(cl.change_info), (no, False))

  def test_get_open_dependencies(self):
    # Originally captured dependencies may change their status with time.
    deps, new = {}, {}
    for num, orig_status, new_status in [
        (1, 'NEW',       'NEW'),
        (2, 'NEW',       'MERGED'),
        (3, 'ABANDONED', 'MERGED'),
        (4, 'ABANDONED', 'NEW'),
      ]:
      deps[num] = gerrit_fakes.dep(num, status=orig_status)
      new[num] = gerrit_fakes.change_info(num, status=new_status)

    self._attempt = gerrit_fakes.singular_attempt(
        dependencies=tuple(deps.values()))
    cl = self._attempt.cls[0]
    gerrit = mock.Mock(gerrit_util.Gerrit, autospec=True)
    newest_chagne_details  = lambda d, **_: (new[d.number], None)
    gerrit.get_change_details_cached.side_effect = newest_chagne_details
    gerrit.get_change_details_ignore_cache.side_effect = newest_chagne_details

    v = gerrit_cq_ability.GerritCQAbilityVerifier(
        self._attempt, [], [], gerrit=gerrit, caching_cria_proxy=None)
    self.assertEqual(v._get_open_dependencies(cl), [deps[1], deps[4]])

  def test_get_open_dependencies_refresh_if_open(self):
    dep = gerrit_fakes.dep(10, status='NEW')
    self._attempt = gerrit_fakes.singular_attempt(dependencies=(dep,))
    cl = self._attempt.cls[0]
    gerrit = mock.Mock(gerrit_util.Gerrit, autospec=True)
    gerrit.get_change_details_cached.return_value = (
        gerrit_fakes.change_info(10, status='NEW'), None)  # stale.
    gerrit.get_change_details_ignore_cache.return_value = (
        gerrit_fakes.change_info(10, status='ABANDONED'), None)
    v = gerrit_cq_ability.GerritCQAbilityVerifier(
        self._attempt, [], [], gerrit=gerrit, caching_cria_proxy=None)
    self.assertEqual(v._get_open_dependencies(cl), [dep])
    gerrit.get_change_details_cached.assert_called_once_with(
        dep, max_cache_age=mock.ANY)
    gerrit.get_change_details_ignore_cache.assert_called_once_with(dep)

  def test_get_unapproved_dependencies(self):
    gerrit = mock.Mock(gerrit_util.Gerrit, autospec=True)
    fresh_cis = {
      1: gerrit_fakes.change_info(1, submittable=True),
      2: gerrit_fakes.change_info(2, submittable=False),
      3: gerrit_fakes.change_info(3, status='MERGED'),
    }
    attempt = gerrit_fakes.singular_attempt(
        number=30, patchset=3,
        dependencies=tuple(gerrit_fakes.dep(i) for i in (1, 2, 3)))
    cl = attempt.cls[0]
    v = gerrit_cq_ability.GerritCQAbilityVerifier(
        attempt, [], [], gerrit=gerrit, caching_cria_proxy=None)
    with mock.patch.object(
        v, '_load_freshest_if_negative',
        side_effect=lambda ci, check: fresh_cis.pop(ci.number)):
      unapproved = v._get_unapproved_dependencies(cl)
    self.assertEqual(
        unapproved,
        [gerrit_fakes.change_info(2, submittable=False)])


_COMMITTER = 'committer@example.com'
_DRYRUNNER = 'dryrunner@example.com'
_CONTRIBUTOR = 'contributor@example.com'
_ANYONE = 'anyone@example.com'


@attr.s
class _ExpectedCLError(object):
  contains = attr.ib(default=None)
  regexp = attr.ib(default=None)  # compiled regexp.


def _match(r):
  return _ExpectedCLError(regexp=re.compile(r, re.MULTILINE))


def _contains(multiline):
  return _ExpectedCLError(contains=textwrap.dedent(multiline).strip())


class GerritCQAbilityTest(unittest.TestCase):
  """Mocks all RPC methods for ease of core logic tests."""

  def setUp(self):
    super(GerritCQAbilityTest, self).setUp()
    self._gerrit = None
    self._add_unique_comment_per_run_mock = mock.patch(
        ('infra_internal.services.cq.pending_manager.gerrit.GerritCL.' +
        'add_unique_comment_per_run'),
        autospec=True).start()
    self._attempt = gerrit_fakes.singular_attempt()
    self._verifier = None
    # Mock all RPCs with side_effect=[] to ensure none are called without
    # expectation in the test.
    name = ('infra_internal.services.cq.verification.gerrit_cq_ability.'
            'GerritCQAbilityVerifier.')
    self._is_committer_mock = mock.patch(
        name + '_is_committer', autospec=True, side_effect=[]).start()
    self._is_dry_runner_mock = mock.patch(
        name + '_is_dry_runner', autospec=True, side_effect=[]).start()
    self._is_dep_open = mock.patch(
        name + '_is_dep_open', autospec=True, side_effect=[]).start()
    self._check_approval = mock.patch(
        name + '_check_approval', autospec=True, side_effect=[]).start()

  def tearDown(self):
    mock.patch.stopall()
    super(GerritCQAbilityTest, self).tearDown()

  def _run_check(
      self, expected_state,
      cl_error = None,
      cl_errors = None,  # {cl.number: _ExpectedCLError}
      reset_verifier=False):
    """Runs a single check, initializing verifier if necessary.

    Can be called multiple times.
    """
    if reset_verifier:
      self._verifier = None
    if self._verifier is None:
      self._verifier = gerrit_cq_ability.GerritCQAbilityVerifier(
          self._attempt, ['committers'], ['dry-runners'], gerrit=self._gerrit,
          caching_cria_proxy=cria_cache.Fake())

    self._verifier.update()

    self.assertEqual(self._verifier.state, expected_state)

    if cl_error:
      assert len(self._attempt.cls) == 1
      assert not cl_errors
      cl_errors = {self._attempt.cls[0].number: cl_error}
      del cl_error

    if cl_errors:
      assert isinstance(cl_errors, dict)
      cl_by_number = {cl.number: cl for cl in self._attempt.cls}
      assert len(cl_by_number) == len(self._attempt.cls), 'non-unique CL nums'
      assert set(cl_errors).issubset(set(cl_by_number))
      for n, exp in sorted(cl_errors.iteritems()):
        cl = cl_by_number[n]
        self.assertIn(cl, self._verifier._failed_cls)
        _, actual_error_message = self._verifier._failed_cls[cl]
        if exp.contains:
          self.assertIn(exp.contains, actual_error_message)
        if exp.regexp:
          self.assertRegexpMatches(actual_error_message, exp.regexp)

  def test_no_crash_on_rpc_error_is_committer(self):
    self._attempt = gerrit_fakes.singular_attempt(
        triggered_by_email='same', owner_email='same', dry_run=False)
    self._is_committer_mock.side_effect = gerrit_cq_ability._RPCError(
        '_is_committer', '')
    self._run_check(expected_state=base.VerifierState.UNTRUSTED_PROCESSING)

  def test_no_crash_on_rpc_error_is_dry_runner(self):
    self._attempt = gerrit_fakes.singular_attempt(
        triggered_by_email='same', owner_email='same', dry_run=True)
    self._is_committer_mock.side_effect = iter([False])
    self._is_dry_runner_mock.side_effect = gerrit_cq_ability._RPCError(
        '_is_dry_runner', '')
    self._run_check(expected_state=base.VerifierState.UNTRUSTED_PROCESSING)

  def test_no_crash_on_rpc_error_get_open_dependencies(self):
    self._attempt = gerrit_fakes.singular_attempt(
        11, triggered_by_email='committer', owner_email='o', dry_run=False,
        dependencies=(gerrit_fakes.dep(12),))
    self._is_committer_mock.side_effect = iter([True])
    self._is_dep_open.side_effect = gerrit_cq_ability._RPCError('err', '')
    self._run_check(expected_state=base.VerifierState.UNTRUSTED_PROCESSING)

  def test_no_crash_on_rpc_error_check_approval(self):
    self._attempt = gerrit_fakes.singular_attempt(
        triggered_by_email='committer', owner_email='o', dry_run=False)
    self._is_committer_mock.side_effect = iter([True])
    self._is_dep_open.side_effect = iter([[]])
    self._check_approval.side_effect = gerrit_cq_ability._RPCError(
        '_check_approval', '')
    self._run_check(expected_state=base.VerifierState.UNTRUSTED_PROCESSING)

  @mock.patch('infra_internal.services.cq.verification.gerrit_cq_ability.'
              '_MAX_CONSECUTIVE_RPC_ERRORS', 2)
  @mock.patch('infra_internal.services.cq.alerts.SendAlert', autospec=True)
  def test_abort_on_too_many_consecutive_rpc_errors(self, send_alert_mock):
    self._attempt = gerrit_fakes.singular_attempt(
        triggered_by_email=_COMMITTER, owner_email=_COMMITTER, dry_run=False)
    self._check_approval.side_effect = iter([
        (True, self._attempt.cls[0].change_info)
    ])
    error = gerrit_cq_ability._RPCError('_is_committer', '')
    self._is_committer_mock.side_effect = iter([
        error, error,
        True,
        error, error, error,
    ])
    self._run_check(expected_state=base.VerifierState.UNTRUSTED_PROCESSING)
    self._run_check(expected_state=base.VerifierState.UNTRUSTED_PROCESSING)
    self.assertEqual(self._verifier._consecutive_rpc_errors, 2)
    self._run_check(expected_state=base.VerifierState.SUCCEEDED)
    self.assertEqual(self._verifier._consecutive_rpc_errors, 0)

    self._run_check(expected_state=base.VerifierState.SUCCEEDED)
    self._run_check(expected_state=base.VerifierState.SUCCEEDED)
    self._run_check(expected_state=base.VerifierState.FAILED)
    self.assertEqual(self._verifier._consecutive_rpc_errors, 3)
    self.assertEqual(1, send_alert_mock.call_count)

  @mock.patch('infra_internal.services.cq.alerts.SendWarning', autospec=True)
  def test_no_missing_votes_yet_not_submittable(self, send_warning_mock):
    self._attempt = gerrit_fakes.singular_attempt(
        triggered_by_email=_COMMITTER, owner_email=_COMMITTER, dry_run=False)
    self._verifier = gerrit_cq_ability.GerritCQAbilityVerifier(
        self._attempt, ['committers'], ['dry-runners'], gerrit=self._gerrit,
        caching_cria_proxy=cria_cache.Fake())
    fresh_ci = attr.evolve(
        gerrit_fakes.change_info(), labels={},
        submittable=False)
    self.assertEqual(fresh_ci.missing_votes_on, [])
    msg = self._verifier._explain_not_approved('msg', fresh_ci)
    self.assertIn('crbug.com/949188', msg)
    self.assertTrue(send_warning_mock.called)

  def test_missing_votes_owners_approval(self):
    self._attempt = gerrit_fakes.singular_attempt(
        triggered_by_email=_COMMITTER, owner_email=_COMMITTER, dry_run=False)
    self._verifier = gerrit_cq_ability.GerritCQAbilityVerifier(
        self._attempt, ['committers'], ['dry-runners'], gerrit=self._gerrit,
        caching_cria_proxy=cria_cache.Fake())
    fresh_ci = attr.evolve(
        gerrit_fakes.change_info(), submittable=False, labels={
          gerrit_cq_ability._MISSING_OWNERS_LABEL: gerrit_util.LabelInfo(),
          'Verified': gerrit_util.LabelInfo(possible_values=(0, 1)),
          'Other-Required': gerrit_util.LabelInfo(possible_values=(0, 1)),
        })
    msg = self._verifier._explain_not_approved('Blah blah', fresh_ci)
    msg_lines = [
        'Blah blah',
        'CL is missing OWNERS approval.',
        'CL is missing the approving votes on Other-Required, Verified labels.',
    ]
    for line in msg_lines:
      self.assertIn(line, msg)

  def test_missing_non_uploader_approval(self):
    self._attempt = gerrit_fakes.singular_attempt(
        triggered_by_email=_COMMITTER, owner_email=_COMMITTER, dry_run=False)
    self._verifier = gerrit_cq_ability.GerritCQAbilityVerifier(
        self._attempt, ['committers'], ['dry-runners'], gerrit=self._gerrit,
        caching_cria_proxy=cria_cache.Fake())
    fresh_ci = attr.evolve(
        gerrit_fakes.change_info(), submittable=False,
        requirements=(
          gerrit_util.Requirement(
              status=gerrit_util.Requirement.Status.OK,
              fallback_text='has been met'),
          gerrit_util.Requirement(
              status=gerrit_util.Requirement.Status.NOT_READY,
              fallback_text='Approval from non-uploader required'),
        ))
    msg = self._verifier._explain_not_approved('Blah blah', fresh_ci)
    self.assertIn('Approval from non-uploader required', msg)
    self.assertNotIn('has been met', msg)

  def _run_check_by_emails(
      self, expected_state,
      assume_approved=None,
      assume_open_deps=None,
      reset_verifier=True,
      **kwargs):
    # Used to ensure self._attempt actually has dependencies as assumed.
    available_deps = set()
    for cl in self._attempt.cls:
      for d in cl.dependencies:
        available_deps.add(d.number)

    # Mocks committer, dryrunner based on email address.
    self._is_committer_mock.side_effect = lambda _, email: email == _COMMITTER
    self._is_dry_runner_mock.side_effect = lambda _, email: email == _DRYRUNNER

    # For each assume_* being None, ensure no calls happen by raising
    # exception otherwise.
    must_not_be_called = Exception('must not be called')

    if assume_approved is None:
      self._check_approval.side_effect = must_not_be_called
    elif isinstance(assume_approved, bool):
      self._check_approval.side_effect = lambda _, ci: (
          (attr.evolve(ci, submittable=True)
           if assume_approved else
           _add_missing_labels(ci, 'Missing-Label')),
          assume_approved)
    elif isinstance(assume_approved, (list, tuple)):
      self._check_approval.side_effect = lambda _, ci: (
          (attr.evolve(ci, submittable=True)
           if ci.number in assume_approved else
           _add_missing_labels(ci, 'Missing-Label')),
          ci.number in assume_approved)
    else:
      assert False, type(assume_approved)

    if assume_open_deps is None:
      self._is_dep_open.side_effect = must_not_be_called
    else:
      assert all(d in available_deps for d in assume_open_deps)
      self._is_dep_open.side_effect = lambda _, dep: (
          dep.number in assume_open_deps)

    return self._run_check(
        expected_state, reset_verifier=reset_verifier, **kwargs)

  def test_non_owner_and_not_committer_fails(self):
    for dry_run in [True, False]:
      for owner in [_ANYONE, _COMMITTER, _DRYRUNNER]:
        self._attempt = gerrit_fakes.singular_attempt(
            triggered_by_email=_CONTRIBUTOR, owner_email=owner, dry_run=dry_run)
        self._run_check_by_emails(
            base.VerifierState.FAILED,
            cl_error=_contains('''
                Committers in this project are members of:
                 * https://host/auth/groups/committers'''))

  def test_owner_no_rights_fails(self):
    for dry_run in [True, False]:
      self._attempt = gerrit_fakes.singular_attempt(
          triggered_by_email=_CONTRIBUTOR, owner_email=_CONTRIBUTOR,
          dry_run=dry_run)
      self._run_check_by_emails(
          base.VerifierState.FAILED,
          cl_error=_contains('''
              Tryjob access is additionally granted to members of:
               * https://host/auth/groups/dry-runners'''))

  def test_dry_run_for_owners_with_privileges(self):
    for owner in [_COMMITTER, _DRYRUNNER]:
      self._attempt = gerrit_fakes.singular_attempt(
          triggered_by_email=owner, owner_email=owner, dry_run=True)
      self._run_check_by_emails(base.VerifierState.SUCCEEDED)

  def test_dry_run_for_committers(self):
    self._attempt = gerrit_fakes.singular_attempt(
        number=111,
        triggered_by_email=_COMMITTER, owner_email=_ANYONE, dry_run=True,
        dependencies=[gerrit_fakes.dep(888), gerrit_fakes.dep(999)])
    self._run_check_by_emails(
        base.VerifierState.SUCCEEDED, assume_approved=[111, 888, 999])

    self._attempt = gerrit_fakes.singular_attempt(
        number=111,
        triggered_by_email=_COMMITTER, owner_email=_ANYONE, dry_run=True,
        dependencies=[
          gerrit_fakes.dep(888, owner_email=_COMMITTER),
          gerrit_fakes.dep(999, owner_email=_CONTRIBUTOR)])
    self._run_check_by_emails(
        base.VerifierState.FAILED, assume_approved=[111],
        cl_error=_contains('https://x-review.example.com/999'))

    self._attempt = gerrit_fakes.singular_attempt(
        number=111,
        triggered_by_email=_COMMITTER, owner_email=_DRYRUNNER, dry_run=True,
        dependencies=[gerrit_fakes.dep(888), gerrit_fakes.dep(999)])
    self._run_check_by_emails(
        base.VerifierState.FAILED, assume_approved=[111, 888],
        cl_error=_match(
            'CQ dry run on CL .+ with dependencies requires either:\n'
            '.+to be triggered by the owner.+, not committer@example.com\n'
            '.+have each dependency authored by a committer OR approved .+\n'))

    # But if all deps are either approved or owned by committers, it's OK:
    self._attempt = gerrit_fakes.singular_attempt(
        number=111,
        triggered_by_email=_COMMITTER, owner_email=_ANYONE, dry_run=True,
        dependencies=[gerrit_fakes.dep(888, owner_email=_COMMITTER)])
    self._run_check_by_emails(
        base.VerifierState.SUCCEEDED, assume_approved=[111, 888])

    # CL owner with dryrun access doesn't need approved deps.
    self._attempt = gerrit_fakes.singular_attempt(
        triggered_by_email=_DRYRUNNER, owner_email=_DRYRUNNER, dry_run=True,
        dependencies=[gerrit_fakes.dep(888), gerrit_fakes.dep(999)])
    self._run_check_by_emails(base.VerifierState.SUCCEEDED)

    # CL owner with committer access doesn't need approved deps.
    self._attempt = gerrit_fakes.singular_attempt(
        triggered_by_email=_COMMITTER, owner_email=_COMMITTER, dry_run=True,
        dependencies=[gerrit_fakes.dep(888), gerrit_fakes.dep(999)])
    self._run_check_by_emails(base.VerifierState.SUCCEEDED)

  def test_full_run(self):
    for role in [_DRYRUNNER, _COMMITTER]:
      for owner, triggered_by in [(role, role), (role, _COMMITTER)]:
        self._attempt = gerrit_fakes.singular_attempt(
            triggered_by_email=triggered_by, owner_email=owner, dry_run=False,
            dependencies=[gerrit_fakes.dep(888), gerrit_fakes.dep(999)])
        self._run_check_by_emails(
            base.VerifierState.FAILED, assume_open_deps=[999],
            cl_error=_contains('https://x-review.example.com/999'))
        self._run_check_by_emails(
            base.VerifierState.FAILED,
            assume_open_deps=[],
            assume_approved=False,
            cl_error=_contains('the approving vote on Missing-Label label'))
        self._run_check_by_emails(base.VerifierState.SUCCEEDED,
                                  assume_approved=True,
                                  assume_open_deps=[])

  def test_full_run_open_deps_cant_combine_cros(self):
    # Tests better error message for CQ projects with many config_group some of
    # which don't allow combining CLs, while others do.
    self._attempt = gerrit_fakes.attempt([
        gerrit_fakes.cqed(34, dry_run=False, triggered_by_email=_DRYRUNNER,
                          owner_email=_DRYRUNNER,
                          project='chromiumos/manifest',
                          dependencies=(gerrit_fakes.dep(33, dry_run=False),)),
    ])
    # Default config_group doesn't allow combining CLs.
    self.assertFalse(self._attempt.is_combine_cls_enabled())
    self._run_check_by_emails(
        base.VerifierState.FAILED,
        assume_open_deps=[33],
        assume_approved=[33, 34],
        cl_error=_contains('Grouping CLs into one CQ attempt is not enabled '
                           'for `chromiumos/manifest` repo.'))

  def _run_check_owner_without_rights(
      self, dry_run, allow_owner_if_submittable,
      dry_runners=('dry-runners', ),
      dependencies=(),
      number=1,
      **kwargs):
    self._attempt = gerrit_fakes.singular_attempt(
        number=number,
        triggered_by_email=_CONTRIBUTOR, owner_email=_CONTRIBUTOR,
        dry_run=dry_run, dependencies=dependencies)
    self._verifier = gerrit_cq_ability.GerritCQAbilityVerifier(
        self._attempt, ['committers'], dry_runners,
        allow_owner_if_submittable=allow_owner_if_submittable,
        gerrit=self._gerrit, caching_cria_proxy=cria_cache.Fake())
    return self._run_check_by_emails(reset_verifier=False, **kwargs)

  def test_owner_no_rights_with_approval_dry_run_success(self):
    self._run_check_owner_without_rights(
        dry_run=True,
        allow_owner_if_submittable=cq_pb2.Verifiers.GerritCQAbility.DRY_RUN,
        assume_approved=True,
        expected_state=base.VerifierState.SUCCEEDED)

    self._run_check_owner_without_rights(
        dry_run=True,
        allow_owner_if_submittable=cq_pb2.Verifiers.GerritCQAbility.COMMIT,
        number=1,
        assume_approved=[1],
        expected_state=base.VerifierState.SUCCEEDED)

  def test_owner_no_rights_with_approval_dry_run_failure(self):
    self._run_check_owner_without_rights(
        dry_run=True,
        allow_owner_if_submittable=cq_pb2.Verifiers.GerritCQAbility.UNSET,
        dry_runners=[], # No dryrunners group configured.
        assume_approved=False,
        expected_state=base.VerifierState.FAILED,
        cl_error=_contains('Only full committers are allowed to trigger CQ'))

    self._run_check_owner_without_rights(
        dry_run=True,
        allow_owner_if_submittable=cq_pb2.Verifiers.GerritCQAbility.UNSET,
        assume_approved=False,
        expected_state=base.VerifierState.FAILED,
        cl_error=_contains(
            'Only full committers OR the CL owner if they have tryjob access '
            'are allowed to trigger CQ dry runs'))

    self._run_check_owner_without_rights(
        dry_run=True,
        allow_owner_if_submittable=cq_pb2.Verifiers.GerritCQAbility.DRY_RUN,
        dry_runners=[], # No dryrunners group configured.
        assume_approved=False,
        expected_state=base.VerifierState.FAILED,
        cl_error=_contains(
            'Only full committers OR the CL owner if the CL is approved '
            'are allowed to trigger CQ dry runs.\n'
            'CL is missing the approving vote on Missing-Label label.'))

    self._run_check_owner_without_rights(
        dry_run=True,
        allow_owner_if_submittable=cq_pb2.Verifiers.GerritCQAbility.COMMIT,
        assume_approved=False,
        expected_state=base.VerifierState.FAILED,
        cl_error=_contains(
            'Only full committers OR the CL owner if '
            'they have tryjob access or the CL is approved '
            'are allowed to trigger CQ dry runs.'))

  def test_owner_no_rights_with_approval_dry_run_failure_open_deps(self):
    self._run_check_owner_without_rights(
        dry_run=True,
        allow_owner_if_submittable=cq_pb2.Verifiers.GerritCQAbility.DRY_RUN,
        number=1,
        dependencies=[gerrit_fakes.dep(99)],
        assume_approved=[1],
        expected_state=base.VerifierState.FAILED,
        cl_error=_match(
            'CQ dry run on CL .+ with dependencies requires to have '
            'dependencies lgtm-ed or authored by a committer'))

  def test_owner_no_rights_with_approval_full_run_success(self):
    self._run_check_owner_without_rights(
        dry_run=False,
        allow_owner_if_submittable=cq_pb2.Verifiers.GerritCQAbility.COMMIT,
        assume_approved=True,
        assume_open_deps=[],
        expected_state=base.VerifierState.SUCCEEDED)

  def test_owner_no_rights_with_approval_full_run_failure(self):
    self._run_check_owner_without_rights(
        dry_run=False,
        allow_owner_if_submittable=cq_pb2.Verifiers.GerritCQAbility.DRY_RUN,
        assume_approved=True,
        assume_open_deps=[],
        expected_state=base.VerifierState.FAILED,
        cl_error=_contains(
            'Only full committers OR the CL owner if they have tryjob access '
            'are allowed to trigger CQ runs'))

  def test_allow_submit_with_open_deps(self):
    self._attempt = gerrit_fakes.singular_attempt(
        triggered_by_email=_COMMITTER, owner_email=_ANYONE, dry_run=False,
        dependencies=[gerrit_fakes.dep(888), gerrit_fakes.dep(999)])
    make_v = lambda **kv: gerrit_cq_ability.GerritCQAbilityVerifier(
        self._attempt, ['committers'], ['dry-runners'],
        gerrit=self._gerrit, **kv)
    # Default (False) case should FAIL verification.
    self._verifier = make_v(allow_submit_with_open_deps=False)
    self._run_check_by_emails(
        base.VerifierState.FAILED, assume_open_deps=[999],
        cl_error=_contains('https://x-review.example.com/999'),
        reset_verifier=False)  # we've set up our own verifier above.

    self._verifier = make_v(allow_submit_with_open_deps=True)
    self._run_check_by_emails(
        base.VerifierState.SUCCEEDED, assume_open_deps=[999],
        assume_approved=True,
        reset_verifier=False)  # we've set up our own verifier above.

  def test_fail_on_outofscope_deps(self):
    deps = (
      gerrit_fakes.dep(33, hostname='x-review.example.com'),
      gerrit_fakes.dep(44, hostname='x-review.example.com', outofscope=True),
      gerrit_fakes.dep(55, hostname='y-review.example.com', outofscope=True),
    )
    self._attempt = gerrit_fakes.singular_attempt(
        triggered_by_email=_COMMITTER, owner_email=_ANYONE, dry_run=False,
        dependencies=deps)
    self._run_check_by_emails(
        base.VerifierState.FAILED, cl_error=_contains('''
          Out of scope dependencies:
            https://x-review.example.com/44
            https://y-review.example.com/55
        '''))

  def test_multi_cls_granted_dry_run(self):
    self._attempt = gerrit_fakes.attempt([
        gerrit_fakes.cqed(33, dry_run=True, triggered_by_email=_COMMITTER,
                          owner_email=_COMMITTER,
                          config_group=mocks.COMBINABLE_CONFIG_GROUP),
        gerrit_fakes.cqed(34, dry_run=True, triggered_by_email=_DRYRUNNER,
                          owner_email=_DRYRUNNER,
                          config_group=mocks.COMBINABLE_CONFIG_GROUP,
                          dependencies=(gerrit_fakes.dep(33, dry_run=True),)),
    ])
    self._run_check_by_emails(base.VerifierState.SUCCEEDED)

  def test_multi_cls_granted_full_run(self):
    self._attempt = gerrit_fakes.attempt([
        gerrit_fakes.cqed(33, dry_run=False, triggered_by_email=_COMMITTER,
                          owner_email=_COMMITTER,
                          config_group=mocks.COMBINABLE_CONFIG_GROUP),
        gerrit_fakes.cqed(34, dry_run=False, triggered_by_email=_DRYRUNNER,
                          owner_email=_DRYRUNNER,
                          config_group=mocks.COMBINABLE_CONFIG_GROUP,
                          dependencies=(gerrit_fakes.dep(33, dry_run=False),)),
    ])
    self._run_check_by_emails(
        base.VerifierState.SUCCEEDED,
        assume_approved=[33, 34])

  def test_single_fails(self):
    self._attempt = gerrit_fakes.singular_attempt(
        11, triggered_by_email=_CONTRIBUTOR, owner_email=_CONTRIBUTOR)
    self._run_check_by_emails(base.VerifierState.FAILED)
    self.assertFalse(self._add_unique_comment_per_run_mock.called)
    _, error_message = self._verifier._failed_cls[self._attempt.cls[0]]
    self.assertEqual(self._verifier.error_message, error_message)

  def test_multi_cls_both_not_allowed(self):
    self._attempt = gerrit_fakes.attempt([
        gerrit_fakes.cqed(33, dry_run=True, triggered_by_email=_ANYONE,
                          config_group=mocks.COMBINABLE_CONFIG_GROUP),
        gerrit_fakes.cqed(34, dry_run=True, triggered_by_email=_ANYONE,
                          config_group=mocks.COMBINABLE_CONFIG_GROUP,
                          dependencies=(gerrit_fakes.dep(33, dry_run=True),)),
    ])
    self._run_check_by_emails(
        expected_state=base.VerifierState.FAILED,
        cl_errors={
          33: _ExpectedCLError(),
          34: _ExpectedCLError(),
        })
    self._add_unique_comment_per_run_mock.assert_has_calls(
        [mock.call(cl, self._gerrit, mock.ANY, send_email=True)
         for cl in self._attempt.cls])
    self.assertEqual(self._verifier.error_message, textwrap.dedent('''
        CQ run can't continue due to errors on these CLs:
         * https://x-review.example.com/33
         * https://x-review.example.com/34
    ''').strip())

  def test_multi_cls_one_not_allowed(self):
    self._attempt = gerrit_fakes.attempt([
        gerrit_fakes.cqed(33, dry_run=True, triggered_by_email=_COMMITTER,
                          owner_email=_COMMITTER,
                          config_group=mocks.COMBINABLE_CONFIG_GROUP),
        # dryrunners can only trigger on their own CLs.
        gerrit_fakes.cqed(34, dry_run=True, triggered_by_email=_DRYRUNNER,
                          owner_email=_ANYONE,
                          config_group=mocks.COMBINABLE_CONFIG_GROUP,
                          dependencies=(gerrit_fakes.dep(33, dry_run=True),)),
    ])
    self._run_check_by_emails(base.VerifierState.FAILED, cl_errors={
      34: _ExpectedCLError(),
    })
    cl34 = [cl for cl in self._attempt.cls if cl.number == 34][0]
    self._add_unique_comment_per_run_mock.assert_has_calls([
      mock.call(cl34, self._gerrit, mock.ANY, send_email=True),
    ])
    self.assertEqual(self._verifier.error_message, textwrap.dedent('''
        CQ run can't continue due to errors on these CLs:
         * https://x-review.example.com/34
    ''').strip())

  def test_multi_cls_one_not_allowed_full_run(self):
    self._attempt = gerrit_fakes.attempt([
        gerrit_fakes.cqed(33, dry_run=False, triggered_by_email=_COMMITTER,
                          owner_email=_COMMITTER,
                          config_group=mocks.COMBINABLE_CONFIG_GROUP),
        gerrit_fakes.cqed(34, dry_run=False, triggered_by_email=_COMMITTER,
                          owner_email=_COMMITTER,
                          config_group=mocks.COMBINABLE_CONFIG_GROUP,
                          dependencies=(gerrit_fakes.dep(33, dry_run=False),)),
    ])
    self._run_check_by_emails(
        base.VerifierState.FAILED,
        assume_approved=[33],
        cl_errors={
          34: _match('CL .+/34 must be approved before triggering CQ')
        })

  def _multi_cls_granted_but_open_deps(self, dry_run):
    self._attempt = gerrit_fakes.attempt([
        gerrit_fakes.cqed(33, dry_run=dry_run, triggered_by_email=_COMMITTER,
                          owner_email=_COMMITTER,
                          config_group=mocks.COMBINABLE_CONFIG_GROUP),
        gerrit_fakes.cqed(34, dry_run=dry_run, triggered_by_email=_DRYRUNNER,
                          owner_email=_DRYRUNNER,
                          config_group=mocks.COMBINABLE_CONFIG_GROUP,
                          dependencies=(
                            gerrit_fakes.dep(32, dry_run=dry_run),
                            gerrit_fakes.dep(33, dry_run=dry_run))),
    ])
    self._run_check_by_emails(
        base.VerifierState.FAILED,
        assume_open_deps=[32],
        assume_approved=[33, 34],
        cl_errors={
          34: _contains('''
              Not yet submitted nor CQ-ed dependencies:
                https://x-review.example.com/32
              '''),
        })

  def test_multi_cls_granted_dry_run_open_deps(self):
    return self._multi_cls_granted_but_open_deps(dry_run=True)

  def test_multi_cls_granted_full_run_open_deps(self):
    return self._multi_cls_granted_but_open_deps(dry_run=False)

  def test_multi_cls_fail_on_outofscope_deps(self):
    cqed33 = gerrit_fakes.cqed(
        33, triggered_by_email=_COMMITTER, owner_email=_COMMITTER,
        config_group=mocks.COMBINABLE_CONFIG_GROUP)
    cqed44 = gerrit_fakes.cqed(
        44, triggered_by_email=_COMMITTER, owner_email=_COMMITTER,
        config_group=mocks.COMBINABLE_CONFIG_GROUP,
        dependencies=[
            gerrit_fakes.dep(22, outofscope=False),
            gerrit_fakes.dep(33, outofscope=True),
        ])
    self._attempt = gerrit_fakes.attempt([cqed33, cqed44])
    self._run_check_by_emails(
        base.VerifierState.FAILED,
        assume_open_deps=[], assume_approved=[33],
        cl_errors={
          44: _contains('CLs out of scope'),
        })

  # Tests for hacks supporting migration off CrOS legacy CQ to (this) CQ.
  _cros_legacy_config_group = cq_pb2.ConfigGroup(
      gerrit=[cq_pb2.ConfigGroup.Gerrit(
          url='https://' + mocks.HOSTNAME,
          projects=[
            cq_pb2.ConfigGroup.Gerrit.Project(
                name='legacy',
                cros_migration=cq_pb2.ConfigGroup.Gerrit.Project.CrOSMigration(
                    luci_percentage=0.0,
                )
            ),
            cq_pb2.ConfigGroup.Gerrit.Project(name='luci'),
          ],
      )],
  )

  def _allowed_cqed(self, project, **kwargs):
    assert project in ('luci', 'legacy')
    # _COMMITTER can trigger dry run if also CL owner.
    return gerrit_fakes.cqed(
        triggered_by_email=_COMMITTER,
        owner_email=_COMMITTER,
        dry_run=True,
        config_group=self._cros_legacy_config_group,
        project=project,
        **kwargs)

  def test_allowed_cqed_helper(self):
    self._attempt = gerrit_fakes.attempt([self._allowed_cqed('luci')])
    self._run_check_by_emails(base.VerifierState.SUCCEEDED)

  def test_delegate_to_cros_cq_no_lcq_vote_yet(self):
    cqed = self._allowed_cqed('legacy')
    self._attempt = gerrit_fakes.attempt([cqed])
    self._gerrit = mock.Mock(gerrit_util.Gerrit, autospec=True)
    self._gerrit.get_change_details_cached.return_value = (
        cqed.change_info, None)
    self._gerrit.get_change_details_ignore_cache.return_value = (
        cqed.change_info, None)
    self._gerrit.add_labels.return_value = (None, None)
    self._gerrit.get_change_details_purge_cache.return_value = (
        cros_migration_test.add_legacy_vote(cqed.change_info), None)
    self._run_check_by_emails(base.VerifierState.UNTRUSTED_PROCESSING)
    self._gerrit.get_change_details_purge_cache.assert_called_once()

  def test_delegate_to_cros_cq_already_set_in_cache(self):
    cqed = self._allowed_cqed('legacy')
    self._attempt = gerrit_fakes.attempt([cqed])
    self._gerrit = mock.Mock(gerrit_util.Gerrit, autospec=True)
    self._gerrit.get_change_details_cached.return_value = (
        cros_migration_test.add_legacy_vote(cqed.change_info), None)
    self._run_check_by_emails(base.VerifierState.UNTRUSTED_PROCESSING)

  def test_delegate_to_cros_cq_fail_to_refresh(self):
    cqed = self._allowed_cqed('legacy')
    self._attempt = gerrit_fakes.attempt([cqed])
    self._gerrit = mock.Mock(gerrit_util.Gerrit, autospec=True)
    self._gerrit.get_change_details_cached.return_value = (
        None, Exception('network failure'))
    self._run_check_by_emails(base.VerifierState.UNTRUSTED_PROCESSING)
    self.assertEqual(self._verifier._consecutive_rpc_errors, 1)

  def test_delegate_to_cros_cq_fail_to_set_lcq(self):
    cqed = self._allowed_cqed('legacy')
    self._attempt = gerrit_fakes.attempt([cqed])
    self._gerrit = mock.Mock(gerrit_util.Gerrit, autospec=True)
    self._gerrit.get_change_details_cached.return_value = (
        cqed.change_info, None)
    self._gerrit.get_change_details_ignore_cache.return_value = (
        cqed.change_info, None)
    self._gerrit.add_labels.return_value = (None, Exception('500'))
    self._gerrit.get_change_details_purge_cache.return_value = (
        cros_migration_test.add_legacy_vote(cqed.change_info), None)
    self._run_check_by_emails(base.VerifierState.UNTRUSTED_PROCESSING)
    self._gerrit.get_change_details_purge_cache.assert_called_once()
    self.assertEqual(self._verifier._consecutive_rpc_errors, 1)
    self._gerrit.get_change_details_purge_cache.assert_called_once()

  def test_delegate_to_cros_cq_many_cls(self):
    c_legacy = self._allowed_cqed('legacy', number=1)
    c_luci = self._allowed_cqed('luci', number=2)
    # Assume c_legacy has already LCQ+1.
    c_legacy = cros_migration_test.add_legacy_vote(c_legacy)
    self._attempt = gerrit_fakes.attempt([c_luci, c_legacy])
    self._gerrit = mock.Mock(gerrit_util.Gerrit, autospec=True)
    self._gerrit.get_change_details_cached.return_value = (
        c_luci.change_info, None)
    self._gerrit.get_change_details_ignore_cache.return_value = (
        c_luci.change_info, None)
    self._gerrit.add_labels.return_value = (None, None)
    self._gerrit.get_change_details_purge_cache.return_value = (
        cros_migration_test.add_legacy_vote(c_luci.change_info), None)
    self._run_check_by_emails(base.VerifierState.UNTRUSTED_PROCESSING)
    self._gerrit.add_labels.assert_called_once()
    self._gerrit.get_change_details_purge_cache.assert_called_once()


def _add_missing_labels(change_info, *names):
  unapproved_label = gerrit_util.LabelInfo(
      possible_values=(0, 1),
      votes=(),
      optional=False,
      approved=False)
  labels = dict(change_info.labels)
  for name in names:
    labels[name] = unapproved_label
  return attr.evolve(change_info, labels=labels, submittable=False)
