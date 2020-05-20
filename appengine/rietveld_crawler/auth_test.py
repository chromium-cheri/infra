# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime
import calendar
import json
import subprocess
import sys
import unittest

from unittest import mock

import auth


class AuthenticatorTest(unittest.TestCase):
  def setUp(self):
    super().setUp()
    self.NOW = datetime.datetime(2019, 10, 17, 12, 30, 59, 0)
    mock.patch('auth._datetime_now', side_effect=self._datetime_now).start()
    mock.patch(
        'subprocess.check_output', side_effect=self._check_output).start()
    self.authenticator = auth.Authenticator()
    self.addCleanup(mock.patch.stopall)

  def _datetime_now(self):
    return self.NOW

  def _check_output(self, *_a, **_kw):
    expiry = self.NOW + auth._MAX_SKEW_S + datetime.timedelta(seconds=1)
    expiry = calendar.timegm(expiry.timetuple())
    return json.dumps({
        'token': f'token_{expiry}',
        'expiry': expiry,
    }).encode('utf-8')

  def test_get_auth_headers(self):
    self.assertEqual(
       {'Authorization': 'Bearer token_1571315490'},
        self.authenticator.get_auth_headers())
    subprocess.check_output.assert_called_once_with(
       ['luci-auth', 'token', '--json-output=-'])

    # Token should be cached.
    subprocess.check_output.reset_mock()
    self.assertEqual(
       {'Authorization': 'Bearer token_1571315490'},
        self.authenticator.get_auth_headers())
    self.assertFalse(subprocess.check_output.called)

    # Time has passed and the token is invalid now.
    self.NOW = self.NOW + auth._MAX_SKEW_S

    subprocess.check_output.reset_mock()
    self.assertEqual(
       {'Authorization': 'Bearer token_1571315520'},
       self.authenticator.get_auth_headers())
    subprocess.check_output.assert_called_once_with(
       ['luci-auth', 'token', '--json-output=-'])


if __name__ == '__main__':
  sys.exit(unittest.main())
