# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Unit tests for errors.py."""

import sys
import unittest

import mock

from infra_internal.services.cq import errors


class ErrorsTest(unittest.TestCase):
  def setUp(self):
    # Fail safe to avoid emailing from tests. Tests should still mock SendAlert
    # or SendWarning as necessary.
    mock.patch('infra_internal.services.cq.alerts.IsProductionHost',
               return_value=False).start()
    self.error_manager = errors.ErrorManager('test')

  def tearDown(self):
    mock.patch.stopall()

  @mock.patch.object(errors._error_counter, 'increment_by', autospec=True)
  def test_report_error_to_mon(self, increment_by_mock):
    try:
      raise NotImplementedError()
    except Exception:
      errors.report_error_to_mon()
    increment_by_mock.assert_called_once_with(1, {
      'type': 'NotImplementedError',
      'filename': 'test/errors_test.py',
    })

  @mock.patch.object(errors._error_counter, 'increment_by', autospec=True)
  def test_report_error_to_mon_custom(self, increment_by_mock):
    errors.report_error_to_mon('myerror')
    increment_by_mock.assert_called_once_with(1, {
      'type': 'myerror',
      'filename': 'test/errors_test.py',
    })

  @mock.patch.object(errors._error_counter, 'increment_by', autospec=True)
  @mock.patch('infra_internal.services.cq.alerts.SendWarning', autospec=True)
  def test_report_error_to_mon_bad_usage(self, sendwarning_mock,
                                         increment_by_mock):
    sys.exc_clear()
    errors.report_error_to_mon()
    self.assertEqual(increment_by_mock.call_count, 0)
    self.assertEqual(sendwarning_mock.call_count, 1)

  def _raiser(self, return_value):
    if return_value == 'raise':
      raise Exception('raise')
    return return_value

  @errors.track_exceptions
  def decorated_track_exceptions(self, return_value):
    return self._raiser(return_value)

  def test_decorator_track_exceptions(self):
    for v in ['whatever', None, 1]:
      self.assertEqual(v, self.decorated_track_exceptions(v))
    with self.assertRaises(Exception) as cm:
      self.decorated_track_exceptions('raise')
    self.assertEqual('raise', cm.exception.message)

  @errors.capture_exceptions
  def decorated_capture_exceptions(self, return_value):
    return self._raiser(return_value)

  def test_decorator_capture_exceptions(self):
    for v in ['whatever', None, 1]:
      self.assertEqual((v, None), self.decorated_capture_exceptions(v))
    result, error = self.decorated_capture_exceptions('raise')
    self.assertEqual(None, result)
    self.assertEqual('raise', error.error_object.message)

  def test_capture_exceptions(self):
    with self.error_manager.capture_exceptions() as ctx:
      err_object = Exception('raise')
      raise err_object
    self.assertEqual(err_object, ctx.error.error_object)

  @mock.patch('infra_internal.services.cq.alerts.SendAlert', autospec=True)
  @mock.patch.object(errors.ErrorManager, '_SUPPRESS_INTERVAL', 0)
  def test_alert_only_after_errors(self, send_alert_mock):
    self.error_manager._error_count = 100
    self.error_manager._total_count = 100
    _, error = self.decorated_capture_exceptions('raise')
    self.assertIsNotNone(error)
    self.assertEqual(1, send_alert_mock.call_count)
    _, error = self.decorated_capture_exceptions('works as intended')
    self.assertIsNone(error)
    self.assertEqual(1, send_alert_mock.call_count)

  @mock.patch.object(errors.ErrorManager, '_now')
  @mock.patch('infra_internal.services.cq.alerts.SendAlert', autospec=True)
  def test_supress_alerts(self, send_alert_mock, now_mock):
    self.error_manager._error_count = 100
    self.error_manager._total_count = 100
    self.error_manager._last_alert_time = 111.0
    now_mock.return_value = 111.0 + 1 + errors.ErrorManager._SUPPRESS_INTERVAL
    self.decorated_capture_exceptions('raise')  # sends alert.
    self.assertEqual(1, send_alert_mock.call_count)
    self.decorated_capture_exceptions('raise')  # no alert.
    self.assertEqual(1, send_alert_mock.call_count)
    self.assertEqual(self.error_manager._last_alert_time, now_mock.return_value)

    now_mock.return_value += 1 + errors.ErrorManager._SUPPRESS_INTERVAL
    self.decorated_capture_exceptions('raise')  # sends alert.
    self.assertEqual(2, send_alert_mock.call_count)
    self.decorated_capture_exceptions('raise')  # no alert.
    self.assertEqual(2, send_alert_mock.call_count)

  @mock.patch('infra_internal.services.cq.alerts.SendAlert', autospec=True)
  def test_manage_unicode_errors(self, send_alert_mock):
    self.error_manager._error_count = 100
    self.error_manager._total_count = 100
    with self.error_manager.capture_exceptions() as ctx:
      raise Exception(u'\U0001F628 is how tandrii@ feels atm.')
    self.assertEqual(ctx.error.message, '? is how tandrii@ feels atm.')
    self.assertEqual(1, send_alert_mock.call_count)
    (title, message), _ = send_alert_mock.call_args
    self.assertIsInstance(title, str)
    self.assertIsInstance(message, str)
