# Copyright (c) 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import mock
import unittest

import crontab

from infra.services.swarm_docker import containers, main_helpers


MAIN_HELPERS = 'infra.services.swarm_docker.main_helpers.'


class TestMainHelpers(unittest.TestCase):
  def setUp(self):
    self.exists = mock.patch('os.path.exists', return_value=False).start()
    self.client = mock.Mock(spec=containers.DockerClient)
    self.client.get_running_containers.return_value = []
    self.cd = mock.Mock(spec=containers.ContainerDescriptor)
    self.args = argparse.Namespace(
        reboot_schedule=None, canary=False, image_name='swarm_docker:latest',
        registry_project='mock-registry', max_container_uptime=240)

  def tearDown(self):
    mock.patch.stopall()

  def launchContainersMocks(self):
    mock.patch(MAIN_HELPERS + 'get_host_uptime', return_value=10).start()
    mock.patch(MAIN_HELPERS + 'flock').start()
    mock.patch(MAIN_HELPERS + 'get_cipd_version', return_value='ver').start()
    return mock.patch(MAIN_HELPERS + 'reboot_host').start()

  def testRebootOnSchedule(self):
    reboot_host = self.launchContainersMocks()
    self.args.reboot_schedule = mock.Mock(spec=crontab.CronTab)
    self.args.reboot_schedule.previous.return_value = -120  # 2 minutes ago
    main_helpers.launch_containers(self.client, [self.cd], self.args)
    reboot_host.assert_called()

  def testNoRebootOnSchedule(self):
    reboot_host = self.launchContainersMocks()
    self.args.reboot_schedule = mock.Mock(spec=crontab.CronTab)
    self.args.reboot_schedule.previous.return_value = -900  # 15 minutes ago
    main_helpers.launch_containers(self.client, [self.cd], self.args)
    reboot_host.assert_not_called()
