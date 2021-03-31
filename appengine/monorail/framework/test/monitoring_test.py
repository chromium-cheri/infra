# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Unit tests for the monitoring module."""

import unittest
from framework import monitoring

COMMON_TEST_FIELDS = monitoring.GetCommonFields(200, 'monorail.v3.MethodName')


class MonitoringTest(unittest.TestCase):

  def testIncrementAPIRequestsCount(self):
    # Non-service account email gets hidden.
    monitoring.IncrementAPIRequestsCount(
        'v3', 'monorail-prod', client_email='client-email@chicken.com')
    self.assertEqual(
        1,
        monitoring.API_REQUESTS_COUNT.get(
            fields={
                'client_id': 'monorail-prod',
                'client_email': 'user@email.com',
                'version': 'v3'
            }))

    # None email address gets replaced by 'anonymous'.
    monitoring.IncrementAPIRequestsCount('v3', 'monorail-prod')
    self.assertEqual(
        1,
        monitoring.API_REQUESTS_COUNT.get(
            fields={
                'client_id': 'monorail-prod',
                'client_email': 'anonymous',
                'version': 'v3'
            }))

    # Service account email is not hidden
    monitoring.IncrementAPIRequestsCount(
        'endpoints',
        'monorail-prod',
        client_email='123456789@developer.gserviceaccount.com')
    self.assertEqual(
        1,
        monitoring.API_REQUESTS_COUNT.get(
            fields={
                'client_id': 'monorail-prod',
                'client_email': '123456789@developer.gserviceaccount.com',
                'version': 'endpoints'
            }))

  def testGetCommonFields(self):
    fields = monitoring.GetCommonFields(200, 'monorail.v3.TestName')
    self.assertEqual(
        {
            'status': 200,
            'name': 'monorail.v3.TestName',
            'is_robot': False
        }, fields)

  def testAddAPIServerDurations(self):
    self.assertIsNone(
        monitoring.API_SERVER_DURATIONS.get(fields=COMMON_TEST_FIELDS))
    monitoring.AddAPIServerDurations(500, COMMON_TEST_FIELDS)
    self.assertIsNotNone(
        monitoring.API_SERVER_DURATIONS.get(fields=COMMON_TEST_FIELDS))

  def testIncrementAPIServerResponseStatusCount(self):
    monitoring.IncrementAPIServerResponseStatusCount(COMMON_TEST_FIELDS)
    self.assertEqual(
        1, monitoring.API_SERVER_RESPONSE_STATUS.get(fields=COMMON_TEST_FIELDS))

  def testAddAPIServerRequesteBytes(self):
    self.assertIsNone(
        monitoring.API_SERVER_REQUEST_BYTES.get(fields=COMMON_TEST_FIELDS))
    monitoring.AddAPIServerRequesteBytes(1234, COMMON_TEST_FIELDS)
    self.assertIsNotNone(
        monitoring.API_SERVER_REQUEST_BYTES.get(fields=COMMON_TEST_FIELDS))

  def testAddAPIServerResponseBytes(self):
    self.assertIsNone(
        monitoring.API_SERVER_RESPONSE_BYTES.get(fields=COMMON_TEST_FIELDS))
    monitoring.AddAPIServerResponseBytes(9876, COMMON_TEST_FIELDS)
    self.assertIsNotNone(
        monitoring.API_SERVER_RESPONSE_BYTES.get(fields=COMMON_TEST_FIELDS))
