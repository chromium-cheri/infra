# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import random
import socket
import string
import subprocess
import unittest

from infra.services.swarm_docker import main_helpers
import mock


MAIN_HELPERS = 'infra.services.swarm_docker.main_helpers.'


class TestCheckHostUfsServing(unittest.TestCase):
  bot_info_json = '''
      {
        "Dimensions": {
          "dut_state": ["%s"],
          "ufs_state": ["ready"],
          "ufs_zone": ["ZONE_SFO36_BROWSER"]
        },
        "State": null,
        "UFSStateInfo": {
          "User": "etphonehome@google.com",
          "Description": ""
        }
      }
  '''
  hostname = 'build243-m4.golo.chromium.org'

  @mock.patch.object(socket, 'getfqdn', autospec=True)
  @mock.patch.object(subprocess, 'Popen', autospec=True)
  def test_check_host_ufs_bot_info_serving_serving(self, mock_popen,
                                                   mock_socket):
    for state in main_helpers.UFS_SERVING_STATES:
      with self.subTest(state=state):
        mock_socket.return_value = self.hostname
        mock_proc = mock.Mock()
        mock_proc.communicate.return_value = (self.bot_info_json % state, None)
        mock_proc.returncode = 0
        mock_popen.return_value = mock_proc
        self.assertTrue(main_helpers.check_host_ufs_bot_info_serving())

  @mock.patch.object(socket, 'getfqdn', autospec=True)
  @mock.patch.object(subprocess, 'Popen', autospec=True)
  def test_check_host_ufs_bot_info_serving_not_serving(self, mock_popen,
                                                       mock_socket):
    mock_socket.return_value = self.hostname
    mock_proc = mock.Mock()
    mock_proc.communicate.return_value = (self.bot_info_json % 'repair', None)
    mock_proc.returncode = 0
    mock_popen.return_value = mock_proc
    self.assertFalse(main_helpers.check_host_ufs_bot_info_serving())

  @mock.patch.object(socket, 'getfqdn', autospec=True)
  @mock.patch.object(subprocess, 'Popen', autospec=True)
  def test_check_host_bot_info_serving_subprocess_error(self, mock_popen,
                                                        mock_socket):
    mock_socket.return_value = self.hostname
    mock_proc = mock.Mock()
    mock_proc.communicate.return_value = ('', 'error')
    mock_proc.returncode = 1
    mock_popen.return_value = mock_proc
    self.assertTrue(main_helpers.check_host_ufs_bot_info_serving())

  @mock.patch.object(socket, 'getfqdn', autospec=True)
  @mock.patch.object(subprocess, 'Popen', autospec=True)
  def test_check_host_bot_info_serving_json_error(self, mock_popen,
                                                  mock_socket):
    mock_socket.return_value = self.hostname
    mock_proc = mock.Mock()
    mock_proc.communicate.return_value = ('{error"', None)
    mock_proc.returncode = 0
    mock_popen.return_value = mock_proc
    self.assertTrue(main_helpers.check_host_ufs_bot_info_serving())

  @mock.patch.object(socket, 'getfqdn', autospec=True)
  def test_check_host_ufs_serving_socket_error(self, mock_socket):
    mock_socket.side_effect = socket.gaierror
    self.assertTrue(main_helpers.check_host_ufs_bot_info_serving())


class TestMainHelpers(unittest.TestCase):
  def setUp(self):
    self.args = argparse.Namespace(
        reboot_schedule=None,
        canary=False,
        docker_version='',
        image_name='swarm_docker:latest',
        registry_project='mock-registry',
        max_container_uptime=240,
        reboot_grace_period=240)

  def testGetUptime(self):
    uptime = '1440.75 103734.55'
    with mock.patch("builtins.open", mock.mock_open(read_data=uptime)) as _:
      self.assertEqual(main_helpers.get_host_uptime(), 24.0125)

  @mock.patch(MAIN_HELPERS + 'fuzz_max_uptime', return_value=60)
  @mock.patch(MAIN_HELPERS + 'get_host_uptime', return_value=70)
  @mock.patch(MAIN_HELPERS + 'reboot_host')
  def testRebootOnMaxHostUptime(self, reboot_host, _, __):
    self.args.max_host_uptime = 60
    self.assertTrue(main_helpers.reboot_gracefully(self.args, []))
    reboot_host.assert_called()

  @mock.patch(MAIN_HELPERS + 'fuzz_max_uptime', return_value=60)
  @mock.patch(MAIN_HELPERS + 'get_host_uptime', return_value=70)
  @mock.patch(MAIN_HELPERS + 'reboot_host')
  def testNoRebootWithContainers(self, reboot_host, _, __):
    self.args.max_host_uptime = 60
    self.assertTrue(main_helpers.reboot_gracefully(self.args, [mock.Mock()]))
    reboot_host.assert_not_called()

  @mock.patch(MAIN_HELPERS + 'fuzz_max_uptime', return_value=60)
  @mock.patch(MAIN_HELPERS + 'get_host_uptime', return_value=310)
  @mock.patch(MAIN_HELPERS + 'reboot_host')
  def testForceRebootAfterGracePeriod(self, reboot_host, _, __):
    self.args.max_host_uptime = 60
    self.assertTrue(main_helpers.reboot_gracefully(self.args, [mock.Mock()]))
    reboot_host.assert_called()

  @mock.patch(MAIN_HELPERS + 'fuzz_max_uptime', return_value=60)
  @mock.patch(MAIN_HELPERS + 'get_host_uptime', return_value=50)
  @mock.patch(MAIN_HELPERS + 'reboot_host')
  def testNoRebootBeforeMaxUptime(self, reboot_host, _, __):
    self.args.max_host_uptime = 60
    self.assertFalse(main_helpers.reboot_gracefully(self.args, [mock.Mock()]))
    reboot_host.assert_not_called()

  @mock.patch('socket.getfqdn')
  def test_deterministic_fuzz(self, mock_gethostname):
    hostname = 'some_hostname'
    fuzz_amount = 113  # md5sum'ed the hostname module 240 (20% of 1200)
    mock_gethostname.return_value = hostname

    fuzzed_max_uptime = main_helpers.fuzz_max_uptime(1200)
    self.assertEqual(fuzzed_max_uptime - 1200, fuzz_amount)

  @mock.patch('socket.getfqdn')
  def test_fuzz_range(self, mock_gethostname):
    # Test a bunch of random hostnames.
    for n in range(1, 101):
      hostname = ''.join(
          [random.choice(string.ascii_lowercase) for _ in range(n)])
      mock_gethostname.return_value = hostname
      fuzzed_amount = main_helpers.fuzz_max_uptime(1200) - 1200
      self.assertGreaterEqual(fuzzed_amount, 0)
      self.assertLess(fuzzed_amount, 240)


class TestUpdateDocker(unittest.TestCase):

  @mock.patch.object(subprocess, 'check_call')
  def test_update(self, mock_subprocess):
    mock_subprocess.side_effect = [None, None]
    self.assertTrue(main_helpers.update_docker(False, 'some-version-123'))
    self.assertIn('docker-ce=some-version-123', mock_subprocess.call_args[0][0])

  @mock.patch.object(subprocess, 'check_call')
  def test_update_canary(self, mock_subprocess):
    mock_subprocess.side_effect = [None, None]
    self.assertTrue(main_helpers.update_docker(True, 'some-version-123'))
    self.assertIn('docker-ce', mock_subprocess.call_args[0][0])
    self.assertNotIn('docker-ce=some-version-123',
                     mock_subprocess.call_args[0][0])

  @mock.patch.object(subprocess, 'check_call')
  def test_update_ignored_failure(self, mock_subprocess):
    mock_subprocess.side_effect = [
        subprocess.CalledProcessError(1, [], 'omg error'), None
    ]
    self.assertTrue(main_helpers.update_docker(False, 'some-version-123'))
    self.assertIn('docker-ce=some-version-123', mock_subprocess.call_args[0][0])

  @mock.patch.object(subprocess, 'check_call')
  def test_update_failure(self, mock_subprocess):
    mock_subprocess.side_effect = [
        None, subprocess.CalledProcessError(1, [], 'omg error')
    ]
    self.assertFalse(main_helpers.update_docker(False, 'some-version-123'))


class TestRebootHost(unittest.TestCase):

  @mock.patch.object(subprocess, 'check_call')
  @mock.patch.object(main_helpers, 'update_docker')
  def test_reboot(self, mock_update, mock_subprocess):
    main_helpers.reboot_host()
    mock_update.assert_not_called()
    mock_subprocess.assert_called()

  @mock.patch.object(subprocess, 'check_call')
  @mock.patch.object(main_helpers, 'update_docker')
  def test_reboot_with_update(self, mock_update, mock_subprocess):
    main_helpers.reboot_host(docker_version='some-version-123')
    mock_update.assert_called()
    mock_subprocess.assert_called()

  @mock.patch.object(subprocess, 'check_call')
  @mock.patch.object(main_helpers, 'update_docker')
  def test_reboot_with_update_failure(self, mock_update, mock_subprocess):
    mock_update.return_value = False
    main_helpers.reboot_host(docker_version='some-version-123')
    mock_update.assert_called()
    mock_subprocess.assert_not_called()

  @mock.patch.object(subprocess, 'check_call')
  def test_reboot_failre(self, mock_subprocess):
    mock_subprocess.side_effect = subprocess.CalledProcessError(
        1, [], 'omg error')
    main_helpers.reboot_host()
    mock_subprocess.assert_called()


if __name__ == '__main__':
  unittest.main()
