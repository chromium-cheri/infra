# Copyright (c) 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import os
import pipes
import socket
import time

from infra.services.swarm_docker import containers


_DOCKER_CGROUP = '/sys/fs/cgroup/devices/docker'


class CrosContainerDescriptor(containers.ContainerDescriptorBase):
  def __init__(self, device, ssh_id_path):
    super(CrosContainerDescriptor, self).__init__()
    self._device = device
    self._ssh_id_path = ssh_id_path

  @property
  def name(self):
    return 'cros_%s' % self._device

  @property
  def shutdown_file(self):
    return '/b/%s.shutdown.stamp' % self._device

  @property
  def lock_file(self):
    return '/var/lock/cros_docker.%s.lock' % self._device

  @property
  def hostname(self):
    this_host = socket.gethostname().split('.')[0]
    return '%s--%s' % (this_host, self._device)

  @property
  def device(self):
    return self._device

  @property
  def ssh_id_path(self):
    return self._ssh_id_path

  def should_create_container(self):
    return True

  def log_started(self):
    logging.debug('Launched new container (%s) for device %s.',
                  self.name, self.device)


class CrosDockerClient(containers.DockerClient):
  def __init__(self):
    super(CrosDockerClient, self).__init__()

  def create_container(self, container_desc, image_name, swarming_url, labels,
                       additional_env=None):
    assert isinstance(container_desc, CrosContainerDescriptor)
    env = {
        'SWARMING_BOT_CROS_HOSTNAME': container_desc.device,
        'CROS_SSH_ID_FILE_PATH': container_desc.ssh_id_path,
    }
    super(CrosDockerClient, self).create_container(
        container_desc, image_name, swarming_url, labels,
        additional_env=env)
