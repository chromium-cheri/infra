# Copyright (c) 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import os
import os.path
import shutil
import sys
import tempfile
import time
import unittest

import mock

from infra.services.sysmon import puppet_metrics
from infra_libs import temporary_directory, ts_mon


class PuppetMetricsTest(unittest.TestCase):
  def setUp(self):
    ts_mon.reset_for_unittest()

  def tearDown(self):
    mock.patch.stopall()

  @mock.patch('sys.platform', 'linux2')
  @mock.patch('os.path.sep', '/')
  def test_exit_status_file_non_windows(self):
    with temporary_directory(prefix='puppet-metrics-test') as tempdir:
      path = os.path.sep.join([tempdir, 'var', 'log', 'puppet'])
      os.makedirs(path)
      exit_status_file = os.path.sep.join([path, 'puppet_exit_status.txt'])
      with open(exit_status_file, 'w') as exit_status_fh:
        exit_status_fh.write('')
      self.assertEqual(
          exit_status_file, puppet_metrics._exit_status_file(tempdir))

  @mock.patch('sys.platform', 'linux2')
  def test_exit_status_file_non_windows_file_not_found(self):
    with temporary_directory(prefix='puppet-metrics-test') as tempdir:
      self.assertIsNone(puppet_metrics._exit_status_file(tempdir))

  @mock.patch('sys.platform', 'windows')
  def test_exit_status_file_windows_c(self):
    with temporary_directory(prefix='puppet-metrics-test') as tempdir:
      path = os.path.join(tempdir, 'C', 'chrome-infra-logs')
      os.makedirs(path)
      exit_status_file = os.path.join(path, 'puppet_exit_status.txt')
      with open(exit_status_file, 'w') as exit_status_fh:
        exit_status_fh.write('')
      self.assertEqual(
          exit_status_file, puppet_metrics._exit_status_file(tempdir))

  @mock.patch('sys.platform', 'windows')
  def test_exit_status_file_windows_e(self):
    with temporary_directory(prefix='puppet-metrics-test') as tempdir:
      path = os.path.join(tempdir, 'E', 'chrome-infra-logs')
      os.makedirs(path)
      exit_status_file = os.path.join(path, 'puppet_exit_status.txt')
      with open(exit_status_file, 'w') as exit_status_fh:
        exit_status_fh.write('')
      self.assertEqual(
          exit_status_file, puppet_metrics._exit_status_file(tempdir))

  @mock.patch('sys.platform', 'windows')
  def test_exit_status_file_windows_file_not_found(self):
    with temporary_directory(prefix='puppet-metrics-test') as tempdir:
      self.assertIsNone(puppet_metrics._exit_status_file(tempdir))

  @mock.patch('infra.services.sysmon.puppet_metrics._exit_status_file',
      autospec=True)
  def test_get_exit_status_file_not_found(self, esf_mock):
    esf_mock.return_value = None
    puppet_metrics.get_puppet_exit_status()

    self.assertIsNone(puppet_metrics.puppet_exit_status.get())

  @mock.patch('infra.services.sysmon.puppet_metrics._exit_status_file',
      autospec=True)
  def test_empty_exit_status_file(self, esf_mock):
    with temporary_directory(prefix='puppet-metrics-test') as tempdir:
      exit_status_file = os.path.join(tempdir, 'puppet_exit_status.txt')
      esf_mock.return_value = exit_status_file
      with open(exit_status_file, 'w') as exit_status_fh:
        exit_status_fh.write('')

      puppet_metrics.get_puppet_exit_status()

      self.assertIsNone(puppet_metrics.puppet_exit_status.get())

  @mock.patch('infra.services.sysmon.puppet_metrics._last_run_file',
      autospec=True)
  def test_empty_yaml_file(self, lrf_mock):
    with temporary_directory(prefix='puppet-metrics-test') as tempdir:
      last_run_file = os.path.join(tempdir, 'last_run_summary.yaml')
      lrf_mock.return_value = last_run_file
      with open(last_run_file, 'w') as last_run_file_fh:
        last_run_file_fh.write('')

      puppet_metrics.get_puppet_summary()

      self.assertIsNone(puppet_metrics.config_version.get())
      self.assertIsNone(puppet_metrics.puppet_version.get())

  @mock.patch('infra.services.sysmon.puppet_metrics._last_run_file',
      autospec=True)
  def test_yaml_file_not_found(self, lrf_mock):
    with temporary_directory(prefix='puppet-metrics-test') as tempdir:
      lrf_mock.return_value = os.path.join(tempdir, 'missing')

      puppet_metrics.get_puppet_summary()

      self.assertIsNone(puppet_metrics.config_version.get())
      self.assertIsNone(puppet_metrics.puppet_version.get())

  @mock.patch('infra.services.sysmon.puppet_metrics._exit_status_file',
      autospec=True)
  def test_invalid_exit_status_file(self, esf_mock):
    with temporary_directory(prefix='puppet-metrics-test') as tempdir:
      exit_status_file = os.path.join(tempdir, 'puppet_exit_status.txt')
      esf_mock.return_value = exit_status_file
      with open(exit_status_file, 'w') as exit_status_fh:
        exit_status_fh.write('"')

      puppet_metrics.get_puppet_exit_status()

      self.assertIsNone(puppet_metrics.puppet_exit_status.get())

  @mock.patch('infra.services.sysmon.puppet_metrics._last_run_file',
      autospec=True)
  def test_invalid_yaml_file(self, lrf_mock):
    with temporary_directory(prefix='puppet-metrics-test') as tempdir:
      last_run_yaml = os.path.join(tempdir, 'last_run_summary.yaml')
      lrf_mock.return_value = last_run_yaml
      with open(last_run_yaml, 'w') as yaml_fh:
        yaml_fh.write('"')

      puppet_metrics.get_puppet_summary()

      self.assertIsNone(puppet_metrics.config_version.get())
      self.assertIsNone(puppet_metrics.puppet_version.get())

  @mock.patch('infra.services.sysmon.puppet_metrics._last_run_file',
      autospec=True)
  def test_file_contains_array(self, lrf_mock):
    with temporary_directory(prefix='puppet-metrics-test') as tempdir:
      last_run_yaml = os.path.join(tempdir, 'last_run_summary.yaml')
      with open(last_run_yaml, 'w') as yaml_fh:
        yaml_fh.write("""\
- one
- two
""")
      lrf_mock.return_value = last_run_yaml

      puppet_metrics.get_puppet_summary()

      self.assertIsNone(puppet_metrics.config_version.get())
      self.assertIsNone(puppet_metrics.puppet_version.get())

  @mock.patch('infra.services.sysmon.puppet_metrics._exit_status_file',
      autospec=True)
  def test_exit_status(self, esf_mock):
    with temporary_directory(prefix='puppet-metrics-test') as tempdir:
      exit_status_file = os.path.join(tempdir, 'puppet_exit_status.txt')
      esf_mock.return_value = exit_status_file
      with open(exit_status_file, 'w') as exit_status_fh:
        exit_status_fh.write('2\n')

      puppet_metrics.get_puppet_exit_status()

      self.assertEqual(2, puppet_metrics.puppet_exit_status.get())

  @mock.patch('infra.services.sysmon.puppet_metrics._last_run_file',
      autospec=True)
  def test_summary(self, lrf_mock):
    with temporary_directory(prefix='puppet-metrics-test') as tempdir:
      last_run_yaml = os.path.join(tempdir, 'last_run_summary.yaml')
      lrf_mock.return_value = last_run_yaml
      with open(last_run_yaml, 'w') as yaml_fh:
        yaml_fh.write("""\
---
  version:
    config: 1440131220
    puppet: "3.6.2"
  resources:
    changed: 1
    failed: 2
    failed_to_restart: 3
    out_of_sync: 4
    restarted: 5
    scheduled: 6
    skipped: 7
    total: 51
  time:
    anchor: 0.01
    apt_key: 0.02
    config_retrieval: 0.03
    exec: 0.04
    file: 0.05
    filebucket: 0.06
    package: 0.07
    schedule: 0.08
    service: 0.09
    total: 0.10
    last_run: 1440132466
  changes:
    total: 4
  events:
    failure: 1
    success: 2
    total: 3
""")

      time_fn = lambda: 1440132466 + 123
      puppet_metrics.get_puppet_summary(time_fn)

      self.assertEqual(1440131220, puppet_metrics.config_version.get())
      self.assertEqual('3.6.2', puppet_metrics.puppet_version.get())

      self.assertEqual(1, puppet_metrics.events.get({'result': 'failure'}))
      self.assertEqual(2, puppet_metrics.events.get({'result': 'success'}))
      self.assertIsNone(puppet_metrics.events.get({'result': 'total'}))

      self.assertEqual(1, puppet_metrics.resources.get({'action': 'changed'}))
      self.assertEqual(2, puppet_metrics.resources.get({'action': 'failed'}))
      self.assertEqual(3, puppet_metrics.resources.get({
          'action': 'failed_to_restart'}))
      self.assertEqual(4,
          puppet_metrics.resources.get({'action': 'out_of_sync'}))
      self.assertEqual(5, puppet_metrics.resources.get({'action': 'restarted'}))
      self.assertEqual(6, puppet_metrics.resources.get({'action': 'scheduled'}))
      self.assertEqual(7, puppet_metrics.resources.get({'action': 'skipped'}))
      self.assertEqual(51, puppet_metrics.resources.get({'action': 'total'}))

      self.assertEqual(0.01, puppet_metrics.times.get({'step': 'anchor'}))
      self.assertEqual(0.02, puppet_metrics.times.get({'step': 'apt_key'}))
      self.assertEqual(0.03, puppet_metrics.times.get({
          'step': 'config_retrieval'}))
      self.assertEqual(0.04, puppet_metrics.times.get({'step': 'exec'}))
      self.assertEqual(0.05, puppet_metrics.times.get({'step': 'file'}))
      self.assertEqual(0.06, puppet_metrics.times.get({'step': 'filebucket'}))
      self.assertEqual(0.07, puppet_metrics.times.get({'step': 'package'}))
      self.assertEqual(0.08, puppet_metrics.times.get({'step': 'schedule'}))
      self.assertEqual(0.09, puppet_metrics.times.get({'step': 'service'}))
      self.assertIsNone(puppet_metrics.times.get({'step': 'total'}))
      self.assertEqual(123, puppet_metrics.age.get())

  @mock.patch('infra.services.sysmon.puppet_metrics._last_run_file',
      autospec=True)
  def test_summary_missing_sections(self, lrf_mock):
    with temporary_directory(prefix='puppet-metrics-test') as tempdir:
      last_run_yaml = os.path.join(tempdir, 'last_run_summary.yaml')
      lrf_mock.return_value = last_run_yaml
      with open(last_run_yaml, 'w') as yaml_fh:
        yaml_fh.write("""\
---
  something_else:
    foo: 123
    bar: 456
""")

      mock_time = mock.create_autospec(time.time, spec_set=True)
      mock_time.return_value = 1440132466 + 123
      puppet_metrics.get_puppet_summary(time_fn=mock_time)

      self.assertIsNone(puppet_metrics.config_version.get())
      self.assertIsNone(puppet_metrics.puppet_version.get())

  @mock.patch('infra.services.sysmon.puppet_metrics._exit_status_file',
      autospec=True)
  def test_exit_status_missing_values(self, esf_mock):
    with temporary_directory(prefix='puppet-metrics-test') as tempdir:
      exit_status_file = os.path.join(tempdir, 'puppet_exit_status.txt')
      esf_mock.return_value = exit_status_file
      with open(exit_status_file, 'w') as exit_status_fh:
        exit_status_fh.write('\n')

      puppet_metrics.get_puppet_exit_status()

      self.assertIsNone(puppet_metrics.puppet_exit_status.get())

  @mock.patch('infra.services.sysmon.puppet_metrics._last_run_file',
      autospec=True)
  def test_summary_missing_values(self, lrf_mock):
    with temporary_directory(prefix='puppet-metrics-test') as tempdir:
      last_run_yaml = os.path.join(tempdir, 'last_run_summary.yaml')
      lrf_mock.return_value = last_run_yaml
      with open(last_run_yaml, 'w') as yaml_fh:
        yaml_fh.write("""\
---
  version:
    config:
    puppet:
""")

      mock_time = mock.create_autospec(time.time, spec_set=True)
      mock_time.return_value = 1440132466 + 123
      puppet_metrics.get_puppet_summary(time_fn=mock_time)

      self.assertIsNone(puppet_metrics.config_version.get())
      self.assertIsNone(puppet_metrics.puppet_version.get())

      puppet_metrics.get_puppet_summary()

      self.assertIsNone(puppet_metrics.config_version.get())
      self.assertIsNone(puppet_metrics.puppet_version.get())
