# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from common.appengine_testcase import AppengineTestCase
from common.model.log import Log


class LogModelTest(AppengineTestCase):
  """tests log class."""

  def setUp(self):
    super(LogModelTest, self).setUp()
    self.ids = {'id': '123'}
    self.log = Log.Create(self.ids)
    self.log.put()

  def testGet(self):
    """Tests ``Get`` method."""
    self.assertEqual(Log.Get(self.ids), self.log)

  def testInfo(self):
    """Tests log info."""
    self.log.info('name1', 'info1')
    self.log.info('name2', 'info2')
    self.assertEqual(self.log.info_logs,
                     {'name1': 'info1', 'name2': 'info2'})

  def testWarning(self):
    """Tests log warning."""
    self.log.warning('name1', 'warning1')
    self.log.warning('name2', 'warning2')
    self.assertEqual(self.log.warning_logs,
                     {'name1': 'warning1', 'name2': 'warning2'})

  def testError(self):
    """Tests log error."""
    self.log.error('name1', 'error1')
    self.log.error('name2', 'error2')
    self.assertEqual(self.log.error_logs,
                     {'name1': 'error1', 'name2': 'error2'})

  def testReset(self):
    """Tests ``Reset`` method."""
    self.log.info('info_name', 'dummy info.')
    self.log.warning('warning_name', 'dummy warning.')
    self.log.error('error_name', 'dummy error.')
    self.assertNotEqual(self.log.info_logs, {})
    self.assertNotEqual(self.log.warning_logs, {})
    self.assertNotEqual(self.log.error_logs, {})
    self.log.Reset()
    self.assertEqual(self.log.info_logs, {})
    self.assertEqual(self.log.warning_logs, {})
    self.assertEqual(self.log.error_logs, {})

  def testToDict(self):
    """Tests ``ToDict`` method."""
    self.assertDictEqual(
        self.log.ToDict(),
        {})

    self.log.info('info_name', 'some info...')
    self.assertDictEqual(
        self.log.ToDict(),
        {'info': {'info_name': 'some info...'}})

    self.log.warning('warning_name', 'some warning...')
    self.assertDictEqual(
        self.log.ToDict(),
        {
            'info': {'info_name': 'some info...'},
            'warning': {'warning_name': 'some warning...'}
        })

    self.log.error('error_name1', 'exception...')
    self.log.error('error_name2', 'exceptions...')
    self.assertDictEqual(
        self.log.ToDict(),
        {
            'info': {'info_name': 'some info...'},
            'warning': {'warning_name': 'some warning...'},
            'error': {'error_name1': 'exception...',
                      'error_name2': 'exceptions...'}
        })
