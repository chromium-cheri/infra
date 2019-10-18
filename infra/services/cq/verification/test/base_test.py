#!/usr/bin/env python
# Copyright 2014 The Chromium Authors. All rights reserved.
# # Use of this source code is governed by a BSD-style license that can be
# # found in the LICENSE file.
#
"""Tests for verification/base.py."""

import collections
import functools
import os
import unittest

import attr

from infra_internal.services.cq import zulu
from infra_internal.services.cq.test import mocks
from infra_internal.services.cq.verification import base


class TestHelper(mocks.TestCase):
  def test_correct_verifier_states_order(self):
    self.assertEqual(sorted(list(base.VerifierState)), [
      base.VerifierState.SUCCEEDED,
      base.VerifierState.PRIVILEGED_PROCESSING,
      base.VerifierState.UNTRUSTED_PROCESSING,
      base.VerifierState.FAILED,
    ])

  def test_has_reached_privileged_processing(self):
    v = base.Verified()
    v.add_verification('1', base.Verifier(
        '1', None, base.VerifierState.SUCCEEDED))
    self.assertEqual(v.get_state(), base.VerifierState.SUCCEEDED)
    self.assertTrue(v.has_reached_privileged_processing())

    v.add_verification('2', base.Verifier(
        '2', None, base.VerifierState.PRIVILEGED_PROCESSING))
    self.assertEqual(v.get_state(), base.VerifierState.PRIVILEGED_PROCESSING)
    self.assertTrue(v.has_reached_privileged_processing())

    v.add_verification('3', base.Verifier(
        '3', None, base.VerifierState.UNTRUSTED_PROCESSING))
    self.assertEqual(v.get_state(), base.VerifierState.UNTRUSTED_PROCESSING)
    self.assertFalse(v.has_reached_privileged_processing())

    v.add_verification('4', base.Verifier(
        '4', None, base.VerifierState.FAILED, error_message='err'))
    self.assertEqual(v.get_state(), base.VerifierState.FAILED)
    self.assertFalse(v.has_reached_privileged_processing())


class TestVerifier(mocks.TestCase):
  def setUp(self):
    super(TestVerifier, self).setUp()
    self.verifier = base.Verifier('test', self.attempt)

  def test_unimplemented_methods(self):
    """Assert that verify and update_status are not implemented in Verifier.

    If this class changes to implement these methods, subclasses must change, as
    well.
    """
    with self.assertRaises(NotImplementedError):
      self.verifier.update()

  def test_why_not(self):
    v = base.Verifier('test', self.attempt)
    self.assertEqual('Processing', v.why_postpone())
    v._set_state(base.VerifierState.SUCCEEDED)
    self.assertIsNone(v.why_postpone())

  def test_state(self):
    v = base.Verifier('test', self.attempt)
    self.assertEqual(v.state, base.VerifierState.UNTRUSTED_PROCESSING)
    self.assertTrue(v._set_state(base.VerifierState.SUCCEEDED))
    self.assertFalse(v._set_state(base.VerifierState.SUCCEEDED))
    self.assertEqual(v.state, base.VerifierState.SUCCEEDED)

    with self.assertRaises(AssertionError):
      v._set_state(base.VerifierState.FAILED, error_message=None)

    self.assertTrue(v._set_state(base.VerifierState.FAILED, 'error_message'))
    self.assertEqual(v.state, base.VerifierState.FAILED)
    self.assertEqual(v.error_message, 'error_message')
    # Changing state from FAILED is not allowed.
    with self.assertRaises(AssertionError):
      self.assertTrue(v._set_state(base.VerifierState.SUCCEEDED))


class TestIsInExperimentPending(unittest.TestCase):
  def test_deterministic(self):
    N = 5
    def test(percentage, *criteria):
      rs = [base.is_in_experiment(percentage, *criteria) for _ in xrange(N)]
      self.assertEqual(len(set(rs)), 1, set(rs))

    test(50, 'criterion')
    test(1, 49)
    test(4, 'mixed', 42, 'and', 1L)

  def test_boundary_usage(self):
    self.assertFalse(base.is_in_experiment(0, 'anything'))
    self.assertFalse(base.is_in_experiment(0))
    self.assertTrue(base.is_in_experiment(100, 'everything'))
    self.assertTrue(base.is_in_experiment(100))

  def test_bad_usage(self):
    with self.assertRaises(AssertionError):
      base.is_in_experiment(-1)
    with self.assertRaises(AssertionError):
      base.is_in_experiment(101)
    with self.assertRaises(AssertionError):
      base.is_in_experiment(float('inf'))
    with self.assertRaises(AssertionError):
      base.is_in_experiment(1, None)
    with self.assertRaises(AssertionError):
      base.is_in_experiment(1, ['not basic'])

  def test_distribuition(self):
    rate = lambda p, N: sum(base.is_in_experiment(p, i, str(i))
                            for i in xrange(N)) / float(N)
    self.assertAlmostEqual(rate( 3, 1000), 0.03, delta=0.01)
    self.assertAlmostEqual(rate(50, 1000), 0.50, delta=0.04)
    self.assertAlmostEqual(rate(97, 1000), 0.97, delta=0.01)


class TestBaseStandalone(unittest.TestCase):
  def test_get_footer_or_tag_values(self):
    f = lambda d: base.get_footer_or_tag_values(d, 'KEY')
    self.assertEqual(f(''), [])
    self.assertEqual(f('KEY=v'), ['v'])
    self.assertEqual(f('Test\n\nKey: 10'), ['10'])
    self.assertEqual(f('Key=15\n\nKEY: abc\nKey1: cd'), ['15', 'abc'])

  def test_match_footer_or_tag(self):
    f = functools.partial(base._match_footer_or_tag,
                          key='commit', value='false')
    self.assertTrue(f('A\nCommit=False'))
    self.assertTrue(f('COMMIT=false'))
    self.assertFalse(f('COMMIT=true'))
    self.assertFalse(f('COMMIT='))

    self.assertTrue(f('A\n\nCommit: False'))
    self.assertFalse(f('A\n\nCommit: True'))
    self.assertFalse(f('Not a footer\nCommit: True'))
    self.assertFalse(f('Not a footer\n\nCommit: True\n'))
    self.assertFalse(f('Not a footer\n\nCommit: True\nBad-footer'))

  def test_them_all(self):
    @attr.s
    class P(object):
      description = attr.ib()
      target_ref = attr.ib(default='refs/heads/master')

    self.assertTrue(base.has_commit_false(P('A\nCommit=False')))
    self.assertFalse(base.has_commit_false(P('COMMIT=true')))
    self.assertTrue(base.has_commit_false(P('A\n\nCommit: False')))

    self.assertTrue(base.should_skip_presubmit(P('NOPRESUBMIT=true')))
    self.assertTrue(base.should_skip_presubmit(P('A\nNOPRESUBMIT=true')))
    self.assertFalse(base.should_skip_presubmit(P('NOPRESUBMIT=false')))
    self.assertFalse(base.should_skip_presubmit(P('NOPRESUBMIT=')))
    self.assertTrue(base.should_skip_presubmit(P('A\n\nNOPRESUBMIT: True')))
    self.assertTrue(base.should_skip_presubmit(P('A\n\nNo-Presubmit: True')))
    self.assertFalse(base.should_skip_presubmit(
        P('A\n\nNo-Presubmit: smthelse')))

    self.assertTrue(base.should_skip_try_job(P('A\nNOTRY=true')))
    self.assertFalse(base.should_skip_try_job(P('NOTRY=false')))
    self.assertTrue(base.should_skip_try_job(P('A\n\nNOTRY: True')))
    self.assertTrue(base.should_skip_try_job(P('A\n\nNo-Try: True')))
    self.assertFalse(base.should_skip_try_job(P('A\n\nNo-Try: smthelse')))

    self.assertTrue(base.should_skip_equivalent_builders(
        P('A\nNO_EQUIVALENT_BUILDERS=True')))
    self.assertTrue(base.should_skip_equivalent_builders(
        P('A\n\nNo-Equivalent-Builders: true')))
    self.assertFalse(base.should_skip_equivalent_builders(
        P('A\n\nNo-Equivalent-Builders: xx')))
    self.assertFalse(base.should_skip_equivalent_builders(P('Blah')))

    self.assertTrue(base.should_avoid_canceling_tryjobs(
        P('A\n\nCQ-Do-Not-Cancel-Tryjobs: true')))
    self.assertFalse(base.should_avoid_canceling_tryjobs(
        P('A\n\nCQ-Do-Not-Cancel-Tryjobs: false')))
    self.assertFalse(base.should_avoid_canceling_tryjobs(
        P('A\n\nCQ-Typo: whatever')))

    self.assertTrue(base.should_skip_tree_checks(P('A\nNOTREECHECKS=true')))
    self.assertTrue(
        base.should_skip_tree_checks(P('A\n\nNo-Tree-Checks: True')))
    self.assertFalse(base.should_skip_tree_checks(P('Default')))
    self.assertFalse(base.should_skip_tree_checks(P('A\nNOTREECHECKS=false')))
    self.assertFalse(base.should_skip_tree_checks(P('Typo\nNoTreeCEHCKS=True')))

  def test_get_misplaced_footer_directive(self):
    f = base.get_misplaced_footer_directive
    self.assertIsNone(f('Blah', 'Key'))
    self.assertEqual(f('Me-Too: 2\n\nActual: footer', 'Me-Too'),
                     'Me-Too: 2')
    self.assertEqual(f('Me-Too:\n\nActual: footer', 'Me-Too'),
                     'Me-Too:')
    self.assertIsNone(f('Me-Too not like footer\n\nActual: footer', 'Me-Too'))
    self.assertIsNone(f('Me-Too: 1\n\nActual: footer\nMe-Too: 2', 'Me-too'))
