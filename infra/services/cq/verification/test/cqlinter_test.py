# Copyright (c) 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import textwrap
import unittest

import mock

from infra_internal.services.cq.pb import cq_pb2
from infra_internal.services.cq.pending_manager import base as pending_base
from infra_internal.services.cq.test import gerrit_fakes
from infra_internal.services.cq.test import mocks
from infra_internal.services.cq.test import test_utils
from infra_internal.services.cq.verification import base
from infra_internal.services.cq.verification import cqlinter


class CQLinterTest(unittest.TestCase):
  def setUp(self):
    super(CQLinterTest, self).setUp()
    self.code_review = object()
    self.add_unique_comment_per_run_mock = mock.patch(
        ('infra_internal.services.cq.pending_manager.gerrit.GerritCL.' +
        'add_unique_comment_per_run'),
        autospec=True).start()
    self.attempt = gerrit_fakes.singular_attempt(
        config_group=test_utils.basic_config().config_groups[0])
    self.verifier = cqlinter.CQLinterVerifier(self.code_review, self.attempt)

  def tearDown(self):
    mock.patch.stopall()
    super(CQLinterTest, self).tearDown()

  def test_smoke(self):
    # Runs all checks as currently configured.
    self.verifier.update()

  def _run_test(self, check):
    with mock.patch.object(cqlinter, '_CHECKS', [check]):
      self.verifier.update()
      logging.debug('status.error_message: %s', self.verifier.error_message)
    return self.verifier

  def test_success(self):
    def fake_check(_):
      return cqlinter.CheckResult()
    verification = self._run_test(fake_check)
    self.assertEqual(verification.state, base.VerifierState.SUCCEEDED)

  def test_warnings_only(self):
    def fake_check(_):
      r = cqlinter.CheckResult()
      r.cl_warnings[self.attempt.cls[0]] = ['warn']
      return r
    verification = self._run_test(fake_check)
    self.assertEqual(verification.state, base.VerifierState.SUCCEEDED)
    self.add_unique_comment_per_run_mock.assert_called_once_with(
        self.attempt.cls[0],
        self.code_review,
        textwrap.dedent('''
            Your CL may be incorrectly using CQ feature(s):
             * warn
        ''').strip(),
        send_email=True)

  def test_warn_and_error_single_cl(self):
    def fake_check(_):
      r = cqlinter.CheckResult()
      r.cl_warnings[self.attempt.cls[0]] = ['specific-warning']
      r.cl_errors[self.attempt.cls[0]] = ['specific-error']
      return r
    verification = self._run_test(fake_check)
    self.assertEqual(verification.state, base.VerifierState.FAILED)
    self.add_unique_comment_per_run_mock.assert_called_once_with(
        self.attempt.cls[0], self.code_review,
        textwrap.dedent('''
            CQ can't continue processing your CL:
             * specific-error
            Your CL may be incorrectly using CQ feature(s):
             * specific-warning
        ''').strip(),
        send_email=True)
    self.assertEqual(
        verification.error_message,
        ('CQ can\'t continue processing your CL due to errors on these CLs:\n'
         ' * https://x-review.example.com/42'))

  def test_warn_and_error_multiple_cl(self):
    self.attempt = gerrit_fakes.attempt([
        gerrit_fakes.cqed(11, config_group=mocks.COMBINABLE_CONFIG_GROUP,
                          dependencies=(gerrit_fakes.dep(12),)),
        gerrit_fakes.cqed(12, config_group=mocks.COMBINABLE_CONFIG_GROUP),
    ])
    cl11, cl12 = sorted(self.attempt.cls, key=lambda cl: cl.number)
    self.verifier = cqlinter.CQLinterVerifier(self.code_review, self.attempt)

    def fake_check(_):
      r = cqlinter.CheckResult()
      r.cl_warnings[cl12] = ['warning12']
      r.cl_warnings[cl11] = ['warning11']
      r.cl_errors[cl11] = ['error11']
      return r

    verification = self._run_test(fake_check)
    self.assertEqual(verification.state, base.VerifierState.FAILED)
    self.add_unique_comment_per_run_mock.assert_has_calls([
      mock.call(
          cl11, self.code_review,
          textwrap.dedent('''
              CQ can't continue processing your CL:
               * error11
              Your CL may be incorrectly using CQ feature(s):
               * warning11
          ''').strip(),
          send_email=True),
      mock.call(
          cl12, self.code_review,
          textwrap.dedent('''
              Your CL may be incorrectly using CQ feature(s):
               * warning12
          ''').strip(),
          send_email=True),
    ])
    # This will be posted to every CL.
    self.assertEqual(
        verification.error_message,
        ('CQ can\'t continue processing your CL due to errors on these CLs:\n'
         ' * https://x-review.example.com/11'))

class ChecksTests(unittest.TestCase):
  def test_no_master_prefix(self):
    r = cqlinter._check_buildbot_builder(mocks.AttemptMock(description='OK'))
    self.assertEqual(r, cqlinter.CheckResult())

    a = mocks.AttemptMock(description='T.\n\nCQ_INCLUDE_TRYBOTS=a:b,c:d,e')
    r = cqlinter._check_buildbot_builder(a)
    self.assertEqual(r.cl_errors[a.cls[0]][0], (
        'Failed to parse additional trybots: bucket and '
        'trybuilders must be separated by : in `a:b,c:d,e`. Correct syntax is '
        '"bucket1:bot1,bot2;bucket2:bot3,bot4".'))

    a = mocks.AttemptMock(description='\n'.join([
      'Title',
      '',
      'CQ_INCLUDE_TRYBOTS=tryserver.chromium:b',
      'BUG=123',
      '',
      'Change-Id: I123',
      'Cq-Include-Trybots: master.infra.try:b',
    ]))
    r = cqlinter._check_buildbot_builder(a)
    self.assertIn(
        ('  master.infra.try\n'
         '  tryserver.chromium\n'),
        r.cl_errors[a.cls[0]][0])

  def test_check_no_equivalent_builders(self):
    self.assertEqual(
        cqlinter._check_metadata_not_in_last_paragraph(mocks.AttemptMock()),
        cqlinter.CheckResult())
    attempt = mocks.AttemptMock(description='\n'.join([
      'No-Try: too high!',
      '',
      'No-Equivalent-Builders: True',
      'BUG=123',
      '',
      'Change-Id: I123',
    ]))
    res = cqlinter._check_metadata_not_in_last_paragraph(attempt)
    warnings = sorted(res.cl_warnings[attempt.cls[0]])
    self.assertEqual(len(warnings), 2)
    for w, key in zip(warnings, sorted(['No-Try', 'No-Equivalent-Builders'])):
      self.assertIn('should be in the last paragraph of CL description', w)
      self.assertIn(key, w)

  def test_check_no_private_changes_for_full_run(self):
    a = mocks.AttemptMock(is_private=False)
    self.assertEqual(cqlinter._check_no_private_changes_for_full_run(a),
                     cqlinter.CheckResult())

    a = mocks.AttemptMock(is_private=True, dry_run=True)
    self.assertEqual(cqlinter._check_no_private_changes_for_full_run(a),
                     cqlinter.CheckResult())

    a = mocks.AttemptMock(is_private=True, dry_run=False)
    res = cqlinter._check_no_private_changes_for_full_run(a)
    self.assertIn('change your CL visibility before submitting to CQ',
                  res.cl_errors[a.cls[0]][0])

  def test_check_no_empty_changes(self):
    a = gerrit_fakes.singular_attempt(filenames=('one',))
    res = cqlinter._check_no_empty_changes(a)
    self.assertEqual(res, cqlinter.CheckResult())

    a = gerrit_fakes.singular_attempt(filenames=())
    res = cqlinter._check_no_empty_changes(a)
    self.assertEqual(len(res.cl_errors.pop(a.cls[0])), 1)

  def test_check_cq_depend_legacy(self):
    def mk_attempt(description):
      return mocks.AttemptMock(description=description)

    self.assertEqual(cqlinter._check_cq_depend_legacy(mk_attempt('ok')),
                     cqlinter.CheckResult())

    attempt = mk_attempt('CQ_DePeNd=whatever the Case')
    res = cqlinter._check_cq_depend_legacy(attempt)
    self.assertIn('no longer supported CQ_DEPEND=',
                  res.cl_errors[attempt.cls[0]][0])

  def test_check_cq_depend_enabled(self):
    def mk_attempt(description):
      return mocks.AttemptMock(description=description)

    self.assertEqual(cqlinter._check_cq_depend(mk_attempt('ok')),
                     cqlinter.CheckResult())

    attempt = mk_attempt('T\n\nCQ-Depend: valid:123')
    self.assertEqual(cqlinter._check_cq_depend(attempt), cqlinter.CheckResult())

    attempt = mk_attempt('CQ-Depend: here is just a warning')
    res = cqlinter._check_cq_depend(attempt)
    self.assertIn('must be in the last paragraph',
                  res.cl_warnings[attempt.cls[0]][0])

    attempt = mk_attempt('T\n\nCQ-Depend: this is error')
    res = cqlinter._check_cq_depend(attempt)
    self.assertIn('malformed', res.cl_errors[attempt.cls[0]][0])

  def test_check_mode_mismatch(self):
    a = gerrit_fakes.singular_attempt()
    self.assertEqual(cqlinter._check_mode_mismatch(a), cqlinter.CheckResult())
    a = gerrit_fakes.attempt([
        gerrit_fakes.cqed(11, dry_run=True),
        gerrit_fakes.cqed(22, dry_run=True),
    ])
    self.assertEqual(cqlinter._check_mode_mismatch(a), cqlinter.CheckResult())

    a = gerrit_fakes.attempt([
        gerrit_fakes.cqed(11, dry_run=True),
        gerrit_fakes.cqed(22, dry_run=False),
    ])
    res = cqlinter._check_mode_mismatch(a)
    self.assertEqual(
        ['this CL\'s CQ+2 does not match CQ+1 of x-review.example.com/11'],
        res.cl_errors[a.cls[1]])

  def test_check_eq_commit_false(self):
    attempt = mocks.AttemptMock(description='ok', dry_run=True)
    self.assertEqual(cqlinter._check_commit_eq_false(attempt),
                     cqlinter.CheckResult())

    attempt = mocks.AttemptMock(description='COMMIT=FALSE', dry_run=True)
    self.assertEqual(cqlinter._check_commit_eq_false(attempt),
                     cqlinter.CheckResult())

    attempt = mocks.AttemptMock(description='T\n\nCOMMIT=FALSE', dry_run=False)
    res = cqlinter._check_commit_eq_false(attempt)
    self.assertEqual(len(res.cl_errors.pop(attempt.cls[0])), 1)

  def test_emails_are_known(self):
    attempt = gerrit_fakes.singular_attempt()
    self.assertEqual(cqlinter._check_emails_are_known(attempt),
                     cqlinter.CheckResult())

    cqed = gerrit_fakes.cqed(owner_email=None, triggered_by_email=None)
    self.assertIsNone(cqed.change_info.owner_email)
    attempt = gerrit_fakes.attempt([cqed])
    self.assertIsNone(attempt.cls[0].triggered_by)

    res = cqlinter._check_emails_are_known(attempt)
    self.assertEqual(len(res.cl_errors.pop(attempt.cls[0])), 1)
