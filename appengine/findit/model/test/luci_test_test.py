# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import datetime

from gae_libs.testcase import TestCase
from model.luci_test import LuciTest


class LuciTestTest(TestCase):

  def testCreateValidDisabledVariants(self):
    luci_project = 'luci_project'
    normalized_step_name = 'normalized_step'
    normalized_test_name = 'normalized_test'
    disabled_variants = set()
    last_updated_time = datetime(2019, 6, 28, 0, 0, 0)

    test = LuciTest.Create(luci_project, normalized_step_name,
                           normalized_test_name, disabled_variants,
                           last_updated_time)
    test.put()

    fetched_tests = LuciTest.query().fetch()
    self.assertEqual(1, len(fetched_tests))
    self.assertIn(test, fetched_tests)

  def testCreateInvalidDisabledVariants(self):
    luci_project = 'luci_project'
    normalized_step_name = 'normalized_step'
    normalized_test_name = 'normalized_test'
    disabled_variants = 999
    last_updated_time = datetime(2019, 6, 28, 0, 0, 0)

    with self.assertRaises(TypeError):
      LuciTest.Create(luci_project, normalized_step_name, normalized_test_name,
                      disabled_variants, last_updated_time)

  def testDisabled(self):
    luci_project = 'luci_project'
    normalized_step_name = 'normalized_step'
    normalized_test_name = 'normalized_test'
    disabled_variants = set()
    last_updated_time = datetime(2019, 6, 28, 0, 0, 0)

    test = LuciTest.Create(
        luci_project=luci_project,
        normalized_step_name=normalized_step_name,
        normalized_test_name=normalized_test_name,
        disabled_variants=disabled_variants,
        last_updated_time=last_updated_time)
    self.assertFalse(test.disabled)

    test.disabled_variants.add(('disabled_variant',))
    self.assertTrue(test.disabled)

  def testGet(self):
    luci_project = 'luci_project'
    normalized_step_name = 'normalized_step'
    normalized_test_name = 'normalized_test'
    disabled_variants = set()
    last_updated_time = datetime(2019, 6, 28, 0, 0, 0)

    test = LuciTest.Create(
        luci_project=luci_project,
        normalized_step_name=normalized_step_name,
        normalized_test_name=normalized_test_name,
        disabled_variants=disabled_variants,
        last_updated_time=last_updated_time)
    test.put()

    retrieved_test = LuciTest.Get(luci_project, normalized_step_name,
                                  normalized_test_name)
    self.assertIsNotNone(retrieved_test)
    self.assertEqual(test, retrieved_test)
