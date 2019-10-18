#!/usr/bin/env python
# Copyright (c) 2012 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Unit tests for cq.py."""

import contextlib
import logging
import os
import StringIO
import sys
import time
import traceback
import unittest

import google.oauth2.credentials
import mock
import requests

from testing_support import trial_dir

from infra_libs import ts_mon

from infra_internal.services.cq import cq
from infra_internal.services.cq import tryjob_cancelator
from infra_internal.services.cq import gerrit_util
from infra_internal.services.cq import project_utils
from infra_internal.services.cq import service_util
from infra_internal.services.cq import zulu
from infra_internal.services.cq.pending_manager import base
from infra_internal.services.cq.test import cmdparser_test
from infra_internal.services.cq.test import mocks
from infra_internal.services.cq.test import test_utils


class CommitQueueTest(trial_dir.TestCase):
  DISABLE_MONITORING_ARGS = [
    '--ts-mon-config-file', 'do NOT use',
    '--ts-mon-credentials', '',
    # This is to prevert ts_mon flush thread to be created.
    '--ts-mon-flush', 'manual',
  ]
  CRED_FILE_ARGS = ['--credential-file', '/dev/null']

  def setUp(self):
    super(CommitQueueTest, self).setUp()
    self.mock(sys, 'stdout', StringIO.StringIO())
    self.mock(sys, 'stderr', StringIO.StringIO())

    ts_mon.reset_for_unittest()

    # ts_mon tries to make a request to the GCE metadata server to get the zone
    # name, but that writes a log line that fails the check in tearDown.
    def fake_get(*_args, **_kwargs):
      raise requests.exceptions.ConnectionError
    self.mock(requests, 'get', fake_get)

    # Setup logging attached to the mocked sys.stderr, printing
    # only the exception name to make tests less fragile.
    handler = logging.StreamHandler()
    formatter = logging.Formatter()
    formatter.formatException = lambda _: traceback.format_exc(0)
    handler.setFormatter(formatter)
    logging.getLogger().handlers = [handler]
    self._time = 1
    self.mock(time, 'time', self._get_time)
    self.mock(project_utils, 'load_config', lambda: {})

  def tearDown(self):
    ts_mon.reset_for_unittest()
    super(CommitQueueTest, self).tearDown()

  def _check(self, pipe, expected):
    msg = self._pop(pipe)
    self.assertEqual(expected, msg)

  def _get_time(self):
    self._time += 10
    return self._time

  @staticmethod
  def _pop(pipe):
    data = getattr(sys, pipe).getvalue()
    setattr(sys, pipe, StringIO.StringIO())
    return data

  def testHelp(self):
    try:
      cq.main(['--help'])
      self.fail()
    except SystemExit as e:
      self.assertEqual(0, e.code)
    self._check('stderr', '')
    output = self._pop('stdout')
    # Cannot compare for the exact string since the formatting depends on the
    # screen size.
    self.assertIn('Minimum delay between each polling loop', output)
    self.assertIn('Run for real instead of dry-run mode which', output)
    self.assertLess(600, len(output), output)

  @contextlib.contextmanager
  def _mock_pm_for_up_to_3_attempt_lookups(self, status_app):
    def load_project(_):
      config = test_utils.basic_config(project='infra', revision='deadbeef')
      pm = base.PendingManager(
          config=config,
          rpc_clients=service_util.RPCClients(status_app),
          tryjob_cancelator=tryjob_cancelator.Cancelator.fake(config))
      pm.get_committer_thread = lambda: mock.create_autospec(
          base.CommitterThread)
      return pm

    with mock.patch(
        'infra_internal.services.cq.cq._load_pending_manager', load_project):
      with mock.patch.object(
          base.PendingManager, 'look_for_new_attempts', autospec=True,
          # Override a key function with a terminating fake on 3rd call.
          side_effect=[None, None, cq._CleanShutdownForTests]):
        yield

  def testFullRunWithSuicideOnConfigChange(self):
    status_app = mocks.AsyncPushStub()
    with self._mock_pm_for_up_to_3_attempt_lookups(status_app):
      with mock.patch('infra_internal.services.cq.project_utils.'
                      'should_commit_suicide_due_to_changed_config',
                      autospec=True, side_effect=[False, True]):
        code = cq.main(
            ['--project', 'test_project', '--no-dry-run',
             '--suicide-on-config-change', '--work-dir', self.root_dir]
            + self.CRED_FILE_ARGS + self.DISABLE_MONITORING_ARGS)
    self.assertEqual(0, code)
    # There is too much monitoring and other stuff in stderr.
    stderr = self._pop('stderr')
    self.assertIn('CQ starting\n', stderr)
    self.assertIn('CQ loop starting\n', stderr)
    self.assertIn('CQ loop was running for', stderr)
    self.assertIn('CQ loop starting\n', stderr)
    self.assertIn('Terminating because config has changed\n', stderr)
    self.assertEqual(status_app.pop_actions(), ['cq_start', 'cq_stop'])

  def testFullRun(self):
    status_app = mocks.AsyncPushStub()
    with self._mock_pm_for_up_to_3_attempt_lookups(status_app):
      with mock.patch('infra_internal.services.cq.project_utils.'
                      'should_commit_suicide_due_to_changed_config',
                      autospec=True) as should_commit_suicide_mock:
        code = cq.main(
            ['--project', 'test_project', '--no-dry-run',
             '--work-dir', self.root_dir]
            + self.CRED_FILE_ARGS + self.DISABLE_MONITORING_ARGS)
        # autospec disables <mock>.assert_not_called() method, so roll our own.
        self.assertFalse(should_commit_suicide_mock.called)
    self.assertEqual(0, code)
    # There is too much monitoring and other stuff in stderr.
    stderr = self._pop('stderr')
    self.assertIn(
        'CQ loop terminating\n'
        'Traceback (most recent call last):\n'
        '_CleanShutdownForTests\n\n',
        stderr)
    self.assertEqual(status_app.pop_actions(), ['cq_start', 'cq_stop'])

  def testDryRun(self):
    status_app = mocks.AsyncPushStub()
    with self._mock_pm_for_up_to_3_attempt_lookups(status_app):
      code = cq.main(
          ['--project', 'test_project', '--work-dir', self.root_dir]
          + self.CRED_FILE_ARGS + self.DISABLE_MONITORING_ARGS)

    self.assertEqual(0, code)
    self._check('stdout', '')
    stderr = self._pop('stderr')
    self.assertIn(
        'CQ loop terminating\n'
        'Traceback (most recent call last):\n'
        '_CleanShutdownForTests\n\n',
        stderr)
    self.assertEqual(status_app.pop_actions(), ['cq_start', 'cq_stop'])

  def test_cipd_package_version_report_no_version_file(self):
    v = cq.Version.determine(cipd_version_file='NOPE')
    self.assertFalse(v.is_known())
    self.assertIn('atypical CQ deployment', v.message)

  def test_cipd_package_version_report_tolerate_malformed(self):
    fname = os.path.join(self.root_dir, 'CIPD_VERSION.json')
    with open(fname, 'w') as f:
      f.write('foo bar is not valid json')
    v = cq.Version.determine(cipd_version_file='NOPE')
    self.assertFalse(v.is_known())
    self.assertIn('ignoring malformed', v.message)
    self.assertIn('ValueError', self._pop('stderr'))

  def test_cipd_package_version_report_tolerate_malformed(self):
    fname = os.path.join(self.root_dir, 'CIPD_VERSION.json')
    with open(fname, 'w') as f:
      f.write('''
        {
          "package_name": "infra_internal/cq/linux-amd64",
          "instance_id": "jBHll0WDcMBhExao-4ExbIijU0VgtnKXuK_825aq308C"
        }
      ''')
    v = cq.Version.determine(cipd_version_file=fname)
    self.assertTrue(v.is_known())
    self.assertEqual('', v.message)
    self.assertEqual(
        v.url(),
        'https://chrome-infra-packages.appspot.com/p/infra_internal/cq/linux-amd64/+/jBHll0WDcMBhExao-4ExbIijU0VgtnKXuK_825aq308C')  # pylint: disable=line-too-long

  def test_cq_version(self):
    # NOTE: this test will produce different result depending on whether it was
    # ran on just unpacked CIPD package.
    # In [git repo root]/build/tests/cq.py there is more precise test which will
    # be run within CIPD package.
    code = cq.run(['version'])
    self.assertIn(code, (0, 1))


class LoadPMTest(trial_dir.TestCase):
  def setUp(self):
    super(LoadPMTest, self).setUp()
    self.send_email_mock = mock.patch(
        'infra_internal.services.cq.alerts._SendEmail', autospec=True).start()
    mock.patch(
        'infra_internal.services.cq.gerrit_util.get_default_credentials',
        return_value=gerrit_util.Credentials(auth=('user', 'token'))).start()
    mock.patch(
        'google.oauth2.service_account.Credentials.from_service_account_file',
        return_value=mock.Mock(
            google.oauth2.service_account.Credentials, autospec=True)).start()
    with open(os.path.join(self.root_dir, '.chromium_cq_status_pwd'), 'w') as f:
      f.write('password')
    self._legacy_events = []
    mock.patch(
        'infra_internal.services.cq.async_push.AsyncPush._enqueue_legacy_event',
        lambda _, packet: self._legacy_events.append(packet.to_dict())).start()
    # hardcode now() to fixed value to ensure text expectations don't depend on
    # actual time of the run.
    now_timestamp = (zulu.utc(2018, 12, 24) - zulu.EPOCH).total_seconds()
    mock.patch(
        'infra_internal.services.cq.async_push.AsyncPush._NOW',
        staticmethod(lambda: now_timestamp)).start()

  def tearDown(self):
    mock.patch.stopall()
    super(LoadPMTest, self).tearDown()

  def test_load_luci_config_project(self, config=None):
    options = cmdparser_test.make_options(self.root_dir, cq_project='chromium')
    options.dry_run = False
    if config is None:
      config = test_utils.basic_config(revision='deadbeef', project='chromium')
    config._project_proto.cq_status_host = 'chromium-cq-status.appspot.com'
    with mock.patch(
        'infra_internal.services.cq.project_utils.load_config',
        autospec=True, return_value=config):
      pm = cq._load_pending_manager(options)
      pm.close()
    self.assertFalse(self.send_email_mock.called)
    return self._legacy_events

  def test_load_luci_config_project_not_found(self):
    with mock.patch(
        'infra_internal.services.cq.project_utils.load_config',
        autospec=True,
        side_effect=project_utils.NotSupportedProjectError('not-found')):
      with self.assertRaises(project_utils.NotSupportedProjectError):
        cq._load_pending_manager(cmdparser_test.make_options(
            self.root_dir, cq_project='not-found'))
    self.assertFalse(self.send_email_mock.called)

  def test_load_luci_config_project_complex(self):
    config = test_utils.basic_config(revision='deadbeef', project='chromium')
    assert len(config.config_groups) >= 2
    config.config_groups[0].gerrit[0].projects[0].name = 'chromium/src'
    config.config_groups[1].gerrit[0].projects[0].name = 'chromium/other'
    return self.test_load_luci_config_project(config)
