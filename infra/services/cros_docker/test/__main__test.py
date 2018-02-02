# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock
import unittest

from infra.services.cros_docker import __main__ as main


class MainTests(unittest.TestCase):
  def test_read_device_list(self):
    device_file = '["somedevice1", "somedevice2"]'
    with mock.patch('__builtin__.open', mock.mock_open(read_data=device_file)):
      devices = main.read_device_list('some_device_path')

    self.assertEqual(devices, ['somedevice1', 'somedevice2'])

  @mock.patch('json.load')
  def test_read_device_wrong_format(self, mock_json):
    mock_json.return_value = 'this is not a list'
    with mock.patch('__builtin__.open', mock.mock_open(read_data='')):
      self.assertRaises(TypeError, main.read_device_list, 'some_device_path')

  @mock.patch('os.path.exists')
  def test_should_dump(self, mock_exists):
    mock_exists.return_value = True
    with mock.patch('__builtin__.open',
                    mock.mock_open(read_data=main.SSH_CONFIG_FILE_CONTENTS)):
      self.assertFalse(main.should_dump_ssh_config())

  @mock.patch('os.path.exists')
  def test_should_dump_no_file(self, mock_exists):
    mock_exists.return_value = False
    self.assertTrue(main.should_dump_ssh_config())

  @mock.patch('os.path.exists')
  def test_should_dump_wrong_contents(self, mock_exists):
    mock_exists.return_value = True
    with mock.patch('__builtin__.open',
                    mock.mock_open(read_data='this aint right')):
      self.assertTrue(main.should_dump_ssh_config())
