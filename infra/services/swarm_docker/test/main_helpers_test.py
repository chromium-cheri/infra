# Copyright (c) 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import datetime
import collections
import docker
import mock
import random
import requests
import string
import time
import unittest

from infra.services.swarm_docker import main_helpers


class TestContainerDescriptor(unittest.TestCase):

  @mock.patch('socket.getfqdn')
  def test_deterministic_fuzz(self, mock_gethostname):
    hostname = 'some_hostname'
    fuzz_amount = 113  # md5sum'ed the hostname module 240
    mock_gethostname.return_value = hostname

    fuzzed_uptime = main_helpers.fuzz_uptime(0)
    self.assertEquals(fuzzed_uptime, fuzz_amount)

  @mock.patch('socket.getfqdn')
  def test_fuzz_range(self, mock_gethostname):
    # Test a bunch of random hostnames.
    for n in xrange(1, 101):
      hostname = ''.join([random.choice(string.lowercase) for _ in xrange(n)])
      mock_gethostname.return_value = hostname
      fuzzed_amount = main_helpers.fuzz_uptime(0)
      self.assertGreaterEqual(fuzzed_amount, 0)
      self.assertLess(fuzzed_amount, 240)
