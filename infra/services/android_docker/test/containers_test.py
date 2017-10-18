# Copyright (c) 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
# pylint: disable=unused-argument

from datetime import datetime
import collections
import docker
import mock
import requests
import unittest

from infra.services.android_docker.containers import AndroidDockerClient
from infra.services.swarm_docker import containers


class FakeDevice(object):
  """Mocks a usb_device.Device"""
  def __init__(self, serial, physical_port):
    self.serial = serial
    self.physical_port = physical_port
    self.major = 0
    self.minor = 0
    self.bus = 0
    self.dev_file_path = ''
    self.battor = None


class FakeBattor(object):
  def __init__(self, tty_path, serial):
    self.tty_path = tty_path
    self.serial = serial
    self.major = 0
    self.minor = 0
    self.syspath = ''


class FakeContainerBackend(object):
  """Mocks the container objects returned from docker's client API.

  containers.Container wraps each one. Mocked here to verify the wrapper class
  behaves correctly.
  """
  def __init__(self, name):
    self.name = name
    self.was_deleted = False
    self.was_started = False
    self.was_stopped = False
    self.is_paused = False
    self.exec_outputs = []
    self.exec_inputs = []
    self.attrs = {}

  def pause(self):
    assert not self.is_paused
    self.is_paused = True

  def unpause(self):
    assert self.is_paused
    self.is_paused = False

  def stop(self, **kwargs):
    self.was_stopped = True

  def exec_run(self, cmd, **kwargs):
    self.exec_inputs.append(cmd)
    return self.exec_outputs.pop(0)


class FakeContainer(object):
  """Used to mock containers.Container"""
  def __init__(self, name):
    self.name = name


class TestAndroidDockerClient(unittest.TestCase):
  def test_container_name(self):
    device = FakeDevice('serial123', 1)
    container_name = AndroidDockerClient.get_container_name(device)
    self.assertEqual(container_name, 'android_serial123')

  @mock.patch('socket.gethostname')
  def test_container_hostname_with_port(self, mock_gethostname):
    mock_gethostname.return_value = 'build123-a4'
    device = FakeDevice('serial123', 1)
    client = AndroidDockerClient([device])
    container_hostname = client._get_container_hostname('android_serial123')
    self.assertEqual(container_hostname, 'build123-a4--device1')

  @mock.patch('socket.gethostname')
  def test_container_hostname_with_serial(self, mock_gethostname):
    mock_gethostname.return_value = 'build123-a4'
    device = FakeDevice('serial123', None)
    client = AndroidDockerClient([device])
    container_hostname = client._get_container_hostname('android_serial123')
    self.assertEqual(container_hostname, 'build123-a4--serial123')

  @mock.patch.object(containers.DockerClient, 'create_container')
  @mock.patch.object(AndroidDockerClient, 'add_device')
  def test_create_container(self, mock_add_device, mock_create_container):
    fake_container = FakeContainer('android_serial3')
    mock_create_container.return_value = fake_container
    device = FakeDevice('serial3', 3)
    client = AndroidDockerClient([device])
    client.create_container('android_serial3', 'image', 'swarm-url.com', {})
    mock_create_container.assert_called_once_with(
        'android_serial3', 'image', 'swarm-url.com', {})
    mock_add_device.assert_called_once_with(fake_container, device)

  @mock.patch.object(containers.DockerClient, 'create_container')
  def test_create_container_with_no_port(self, mock_create_container):
    device = FakeDevice('serial3', None)
    client = AndroidDockerClient([device])
    client.create_container('android_serial3', 'image', 'swarm-url.com', {})
    mock_create_container.assert_not_called()

  @mock.patch.object(containers, '_DOCKER_VOLUMES', {})
  def test_get_volumes(self):
    volumes = AndroidDockerClient([])._get_volumes('/b/android_serial3')
    self.assertEquals(volumes.get('/opt/infra-android'),
                      {'bind': '/opt/infra-android', 'mode': 'ro'})

  def test_get_env(self):
    env = AndroidDockerClient([])._get_env('')
    self.assertEquals(env.get('ADB_LIBUSB'), '0')


class TestAddDevice(unittest.TestCase):
  def setUp(self):
    self.container_backend = FakeContainerBackend('container1')
    self.container = containers.Container(self.container_backend)

  @mock.patch('time.sleep')
  @mock.patch('os.open')
  @mock.patch('os.write')
  @mock.patch('os.close')
  @mock.patch('os.path.exists')
  def test_add_device(self, mock_path_exists, mock_close, mock_write, mock_open,
                      mock_sleep):
    mock_sleep.return_value = None
    mock_path_exists.return_value = True
    self.container_backend.attrs = {'Id': 'abc123'}
    self.container_backend.exec_outputs = ['', '']
    device = FakeDevice('serial1', 1)
    device.major = 111
    device.minor = 9
    device.bus = 1
    device.dev_file_path = '/dev/bus/usb/001/123'
    AndroidDockerClient.add_device(self.container, device)

    self.assertTrue('abc123' in mock_open.call_args[0][0])
    # Ensure the device's major and minor numbers were written to the
    # cgroup file.
    self.assertEqual(mock_write.call_args[0][1], 'c 111:9 rwm')
    self.assertTrue(mock_close.called)
    self.assertFalse(self.container_backend.is_paused)

  @mock.patch('time.sleep')
  @mock.patch('os.open')
  @mock.patch('os.path.exists')
  def test_add_device_missing_cgroup(self, mock_path_exists, mock_open,
                                     mock_sleep):
    mock_sleep.return_value = None
    mock_path_exists.return_value = False
    self.container_backend.attrs = {'Id': 'abc123'}
    self.container_backend.exec_outputs = ['']
    device = FakeDevice('serial1', 1)

    AndroidDockerClient.add_device(self.container, device)

    self.assertFalse(mock_open.called)
    self.assertEquals(len(self.container_backend.exec_inputs), 1)
    self.assertFalse(self.container_backend.is_paused)

  @mock.patch('time.sleep')
  @mock.patch('os.open')
  @mock.patch('os.write')
  @mock.patch('os.close')
  @mock.patch('os.path.exists')
  def test_add_device_os_open_error(self, mock_path_exists, mock_close,
                                    mock_write, mock_open, mock_sleep):
    mock_sleep.return_value = None
    mock_path_exists.return_value = True
    mock_open.side_effect = OSError('omg open error')
    self.container_backend.attrs = {'Id': 'abc123'}
    self.container_backend.exec_outputs = ['']
    device = FakeDevice('serial1', 1)
    device.major = 111
    device.minor = 9
    AndroidDockerClient.add_device(self.container, device)

    self.assertTrue('abc123' in mock_open.call_args[0][0])
    self.assertFalse(mock_write.called)
    self.assertFalse(mock_close.called)
    self.assertEquals(len(self.container_backend.exec_inputs), 1)
    self.assertFalse(self.container_backend.is_paused)

  @mock.patch('time.sleep')
  @mock.patch('os.open')
  @mock.patch('os.write')
  @mock.patch('os.close')
  @mock.patch('os.path.exists')
  def test_add_device_os_write_error(self, mock_path_exists, mock_close,
                                     mock_write, mock_open, mock_sleep):
    mock_sleep.return_value = None
    mock_path_exists.return_value = True
    mock_write.side_effect = OSError('omg write error')
    self.container_backend.attrs = {'Id': 'abc123'}
    self.container_backend.exec_outputs = ['']
    device = FakeDevice('serial1', 1)
    device.major = 111
    device.minor = 9
    AndroidDockerClient.add_device(self.container, device)

    self.assertTrue('abc123' in mock_open.call_args[0][0])
    self.assertEquals(mock_write.call_args[0][1], 'c 111:9 rwm')
    self.assertTrue(mock_close.called)
    self.assertEquals(len(self.container_backend.exec_inputs), 1)
    self.assertFalse(self.container_backend.is_paused)

  @mock.patch('time.sleep')
  @mock.patch('os.open')
  @mock.patch('os.write')
  @mock.patch('os.close')
  @mock.patch('os.path.exists')
  def test_add_device_with_battor(self, mock_path_exists, mock_close,
                                  mock_write, mock_open, mock_sleep):
    mock_sleep.return_value = None
    mock_path_exists.return_value = True
    self.container_backend.attrs = {'Id': 'abc123'}
    self.container_backend.exec_outputs = ['', '', '']
    device = FakeDevice('serial1', 1)
    device.major = 111
    device.minor = 9
    device.bus = 1
    device.dev_file_path = '/dev/bus/usb/001/123'
    battor = FakeBattor('/dev/ttyBattor', 'battorSerial1')
    battor.major = 189
    battor.minor = 0
    battor.syspath = '/devices/usb/1/2/3/pci123/'
    device.battor = battor
    AndroidDockerClient.add_device(self.container, device)

    self.assertTrue('abc123' in mock_open.call_args[0][0])
    # Ensure the device's major and minor numbers were written to the
    # cgroup file, followed by the battor's major and minor numbers.
    self.assertEqual(
        mock_write.call_args_list[0],
        mock.call(mock_open.return_value, 'c 111:9 rwm'))
    self.assertEqual(
        mock_write.call_args_list[1],
        mock.call(mock_open.return_value, 'c 189:0 rwm'))

    # Ensure the device's and battor's dev files were removed then created and
    # the battor's udevadm db entry was updated.
    self.assertEquals(self.container_backend.exec_inputs[0], 'rm -rf /dev/bus')
    self.assertEquals(
        self.container_backend.exec_inputs[1], 'rm /dev/ttyBattor')
    self.assertTrue(
        'mknod /dev/bus/usb/001/123' in self.container_backend.exec_inputs[2])
    self.assertTrue(
        'mknod /dev/ttyBattor' in self.container_backend.exec_inputs[2])
    self.assertTrue(
        'udevadm test /devices/usb/1/2/3/pci123/' in
        self.container_backend.exec_inputs[2])

    self.assertTrue(mock_close.called)
    self.assertFalse(self.container_backend.is_paused)
