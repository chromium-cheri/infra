# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock
import unittest

from infra.services.android_docker import __main__ as main


class MainTests(unittest.TestCase):
  def setUp(self):
    # 100 GB disk
    self.disk = mock.MagicMock()
    self.disk.f_bsize = 4096
    self.disk.f_blocks = 25 * 1024 * 1024

    # 123.25 TB disk
    self.big_disk = mock.MagicMock()
    self.big_disk.f_bsize = 4096
    self.big_disk.f_blocks = 123.25 * 1024 * 1024 * 256

  @mock.patch('os.statvfs')
  def test_disk_partitioning_no_devices(self, mock_stat):
    mock_stat.return_value = self.disk
    devices = []

    cache_size = main.get_disk_partition_size('some_path', devices)

    # (100 GB * 0.8) / 7 ~= 11.5 GB
    self.assertGreater(cache_size, 11 * 1024 * 1024 * 1024)
    self.assertLess(cache_size, 12 * 1024 * 1024 * 1024)
    self.assertEqual(cache_size % self.disk.f_bsize, 0)

  @mock.patch('os.statvfs')
  def test_disk_partitioning_many_devices(self, mock_stat):
    mock_stat.return_value = self.disk
    devices = ['device%d' % i for i in range(1, 11)]

    cache_size = main.get_disk_partition_size('some_path', devices)

    # (100 GB * 0.8) / 10 ~= 8 GB
    self.assertGreater(cache_size, 7 * 1024 * 1024 * 1024)
    self.assertLess(cache_size, 9 * 1024 * 1024 * 1024)
    self.assertEqual(cache_size % self.disk.f_bsize, 0)

  @mock.patch('os.statvfs')
  def test_disk_partitioning_big_disk(self, mock_stat):
    mock_stat.return_value = self.big_disk
    devices = []

    cache_size = main.get_disk_partition_size('some_path', devices)

    # (123.25 TB * 0.8) / 7 ~= 14 TB
    self.assertGreater(cache_size, 14 * 1024 * 1024 * 1024 * 1024)
    self.assertLess(cache_size, 15 * 1024 * 1024 * 1024 * 1024)
    self.assertEqual(cache_size % self.disk.f_bsize, 0)

