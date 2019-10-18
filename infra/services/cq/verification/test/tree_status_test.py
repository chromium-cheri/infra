#!/usr/bin/env python
# Copyright (c) 2011 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Unit tests for verification/tree_status.py."""

import calendar
import json
import StringIO
import unittest
import urllib2

import mock

from infra_internal.services.cq.test import mocks
from infra_internal.services.cq.verification import base
from infra_internal.services.cq.verification import tree_status


class TreeStatusVerifierTest(unittest.TestCase):
  def setUp(self):
    super(TreeStatusVerifierTest, self).setUp()
    reference = calendar.timegm((2010, 1, 1, 12, 0, 0, 0, 0, -1))
    mock.patch(
        'infra_internal.services.cq.verification.tree_status._time',
        lambda: reference).start()

    def urlopen(_):
      if self.urlrequests:
        return StringIO.StringIO(json.dumps(self.urlrequests.pop(0)))
      raise urllib2.URLError('NOPE')

    self.urlrequests = []
    mock.patch('urllib2.urlopen', urlopen).start()

    self.attempt = mocks.AttemptMock(number=23, description='blah')
    self.verifier = tree_status.TreeStatusVerifier('http://tree', self.attempt)

  def tearDown(self):
    super(TreeStatusVerifierTest, self).tearDown()
    mock.patch.stopall()

  @mock.patch('urllib2.urlopen')
  def test_sets_user_agent_on_requests(self, urlopen_mock):
    urlopen_mock.return_value = StringIO.StringIO(json.dumps({
      'date': '2010-01-01 11:57:00.0',
      'general_state': 'closed',
      'message': 'Bar',
    }))
    self.verifier.postpone()
    self.assertEqual(urlopen_mock.call_args[0][0].get_header('User-agent'),
                     'Commit-Queue Service')

  def test_closed(self):
    self.urlrequests = [
      {
        'date': '2010-01-01 11:57:00.0',
        'general_state': 'closed',
        'message': 'Bar',
      },
    ]
    self.assertTrue(self.verifier.postpone())
    self.assertEqual(u'Tree is currently not open: Bar',
                     self.verifier.why_postpone())
    self.assertEqual([], self.urlrequests)

  def test_open(self):
    self.urlrequests = [
      {
        'date': '2010-01-01 11:57:00.0',
        'general_state': 'open',
        'message': 'Bar',
      },
    ]
    self.assertFalse(self.verifier.postpone())
    self.assertIsNone(self.verifier.why_postpone())
    self.assertEqual([], self.urlrequests)

  def test_skip_tree_check(self):
    self.urlrequests = [
      {
        'date': '2010-01-01 11:58:00.0',
        'general_state': 'throttled',
        'message': 'Baz',
      },
    ]

    self.attempt = mocks.AttemptMock(
        description='T\n\nNOTREECHECKS=True\nBug: 123')
    self.verifier = tree_status.TreeStatusVerifier('http://tree', self.attempt)
    self.assertFalse(self.verifier.postpone())
    self.assertIsNone(self.verifier.why_postpone())
    # None of the urls should have been opened since it is a skip request.
    self.assertTrue(len(self.urlrequests[0]) == 3)

  def test_state(self):
    self.assertEqual(base.VerifierState.SUCCEEDED, self.verifier.state)
    self.assertEqual([], self.urlrequests)

  def test_postpone(self):
    """Exercise the code path where urlopen fails."""
    # postpone will fail because we haven't populated urlrequests
    self.assertEqual([], self.urlrequests)
    self.assertTrue(self.verifier.postpone())

  def test_throttled(self):
    self.urlrequests = [
      {
        'date': '2010-01-01 11:57:00.0',
        'general_state': 'throttled',
        'message': 'Bar',
      },
    ]
    self.assertFalse(self.verifier.postpone())
    self.assertIsNone(self.verifier.why_postpone())
    self.assertEqual([], self.urlrequests)

  def test_garbage(self):
    """Treat garbage status as not open."""
    self.urlrequests = [
      {
        'date': '2010-01-01 11:57:00.0',
        'general_state': 'gobuldeegook',
        'message': 'Bar',
      },
    ]
    self.assertTrue(self.verifier.postpone())
    self.assertEqual(u'Tree is currently not open: Bar',
                     self.verifier.why_postpone())
    self.assertEqual([], self.urlrequests)
