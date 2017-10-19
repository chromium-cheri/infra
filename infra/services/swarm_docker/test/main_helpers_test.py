# Copyright (c) 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import logging
import mock
import subprocess
import unittest

from infra.services.swarm_docker import main_helpers
from infra.services.swarm_docker import containers


class TestMainHelpers(unittest.TestCase):
  def test_add_launch_arguments_smoke(self):
    parser = argparse.ArgumentParser()
    main_helpers.add_launch_arguments(parser)
    parser.parse_args('')

  @mock.patch('logging.getLogger')
  @mock.patch('logging.handlers.RotatingFileHandler', auto_spec=True)
  @mock.patch('logging.StreamHandler', auto_spec=True)
  def test_configure_logging_smoke(
      self, _mock_stream_handler, _mock_file_handler, mock_get_logger):
    mock_get_logger.return_value = mock.Mock(spec=logging.Logger)
    main_helpers.configure_logging('my_log.log', 'prefix ', False)

  @mock.patch('subprocess.check_call')
  def test_reboot_host(self, mock_check_call):
    mock_check_call.side_effect = [None, subprocess.CalledProcessError(1, '')]
    main_helpers.reboot_host()
    mock_check_call.assert_called_once_with(['sudo', '-n', '/sbin/reboot'])
    main_helpers.reboot_host()

  @mock.patch('os.path.exists')
  def test_get_cipd_version(self, mock_exists):
    mock_exists.return_value = False
    self.assertIsNone(main_helpers.get_cipd_version())
    mock_exists.return_value = True
    mock_open = mock.mock_open(read_data='{"instance_id": "id123"}')
    with mock.patch.object(main_helpers, 'open', mock_open, create=True):
      self.assertEquals(main_helpers.get_cipd_version(), 'id123')
      mock_open.assert_called_once_with(main_helpers._CIPD_VERSION_FILE)
      mock_open.side_effect = [IOError()]
      self.assertIsNone(main_helpers.get_cipd_version())

  def test_get_host_uptime(self):
    mock_open = mock.mock_open()
    with mock.patch.object(main_helpers, 'open', mock_open, create=True):
      mock_open.return_value.readline.return_value = '600.00 100.0'
      self.assertAlmostEquals(main_helpers.get_host_uptime(), 10)
      mock_open.assert_called_once_with('/proc/uptime')

  @mock.patch('sys.exit')
  @mock.patch.object(main_helpers, 'reboot_host')
  @mock.patch('sys.platform', 'linux2')
  def test_main_wrapper(self, mock_reboot_host, mock_sys_exit):
    main_helpers.main_wrapper(lambda: 42)
    mock_sys_exit.assert_called_once_with(42)

    def raiseExc(exc_class):
      raise exc_class()

    with self.assertRaises(IOError):
      main_helpers.main_wrapper(lambda: raiseExc(IOError))

    main_helpers.main_wrapper(lambda: raiseExc(containers.FrozenEngineError))
    mock_reboot_host.assert_called_once_with()

  @mock.patch('sys.exit')
  @mock.patch('sys.platform', 'darwin')
  def test_main_wrapper_non_linux(self, mock_sys_exit):
    main_helpers.main_wrapper(lambda: 42)
    mock_sys_exit.assert_any_call(1)
