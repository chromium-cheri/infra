# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Unit tests for alerts.py."""

import datetime
import unittest

import mock

from infra_internal.services.cq import alerts
from infra_internal.services.cq import zulu


class CQAlert(unittest.TestCase):
  def setUp(self):
    self._smtp_init_mock = mock.patch('smtplib.SMTP', autospec=True).start()
    self._getfqdn_mock = mock.patch('socket.getfqdn', autospec=True).start()

  def tearDown(self):
    mock.patch.stopall()

  def _set_in_prod(self):
    self._getfqdn_mock.reset_mock()
    self._getfqdn_mock.return_value = 'cq2.golo.chromium.org'
    self.assertTrue(alerts.IsProductionHost())

  def _set_not_in_prod(self):
    self._getfqdn_mock.reset_mock()
    self._getfqdn_mock.return_value = 'some.where.else.example.org'
    self.assertFalse(alerts.IsProductionHost())

  def _get_sent_email_body(self):
    """Returns body of email that must have been sent."""
    # 1 instance of smtplib.SMTP only.
    self.assertEqual(self._smtp_init_mock.call_count, 1)
    smtp_mock = self._smtp_init_mock.return_value
    self.assertEqual(smtp_mock.sendmail.call_count, 1)
    _from, _to, msg = smtp_mock.sendmail.call_args[0]
    return msg

  @mock.patch('logging.warning', autospec=True)
  def test_no_prod_no_alert(self, log_warn_mock):
    self._set_not_in_prod()
    alerts.SendAlert('test-subj', 'test-msg')
    self.assertFalse(self._smtp_init_mock.called)
    self.assertIn('Would send alert if running in production.',
                  log_warn_mock.call_args[0][0])

  def test_send_alert_in_prod(self):
    self._set_in_prod()
    alerts.SendAlert('test-subj', 'test-msg')
    self.assertIn('test-subj', self._get_sent_email_body())
    self.assertIn('test-msg', self._get_sent_email_body())
    self.assertIn('time: ', self._get_sent_email_body())

  def _simulate_alert(self, fmt_stack, fmt_exc):
    def raiser():
      raise ValueError('oops')

    def caller():
      try:
        raiser()
      except ValueError:
        alerts.SendAlert('test-subj', 'test-msg',
                            fmt_stack=fmt_stack, fmt_exc=fmt_exc)
    caller()

  def test_stack_trace_of_alert_sender(self):
    self._set_in_prod()
    self._simulate_alert(fmt_stack=True, fmt_exc=False)
    self.assertIn('caller()', self._get_sent_email_body())
    self.assertNotIn('raiser()', self._get_sent_email_body())

  def test_stack_trace_of_exception_raiser(self):
    self._set_in_prod()
    self._simulate_alert(fmt_stack=False, fmt_exc=True)
    self.assertNotIn('caller()', self._get_sent_email_body())
    self.assertIn('raiser()', self._get_sent_email_body())
    self.assertIn('raise ValueError', self._get_sent_email_body())

  @mock.patch('infra_internal.services.cq.zulu.now', autospec=True)
  def test_suppress_based_on_alert_key(self, now_mock):
    self._set_in_prod()
    now_mock.side_effect = iter([
      zulu.EPOCH + datetime.timedelta(days=1),
      zulu.EPOCH + datetime.timedelta(days=1, seconds=1),
      zulu.EPOCH + datetime.timedelta(days=2) + alerts._SUPPRESS_INTERVAL,
    ])
    alerts.SendWarning('subj1', 'body1', alert_key='xxx')
    self.assertEqual(self._smtp_init_mock.call_count, 1)
    # Too soon, must be suppressed.
    alerts.SendWarning('subj2', 'body2', alert_key='xxx')
    self.assertEqual(self._smtp_init_mock.call_count, 1)
    # Enough time passed, must be sent.
    alerts.SendWarning('subj3', 'body3', alert_key='xxx')
    self.assertEqual(self._smtp_init_mock.call_count, 2)
