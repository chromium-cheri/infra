# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import datetime

from gae_libs.testcase import TestCase
from model.test_inventory import LuciTest


class LuciTestTest(TestCase):

  def testCreateValidDisabledVariants(self):
    luci_project = 'luci_project'
    normalized_step_name = 'normalized_step'
    normalized_test_name1 = 'normalized_test1'
    normalized_test_name2 = 'normalized_test2'
    normalized_test_name3 = 'normalized_test3'
    normalized_test_name4 = 'normalized_test4'
    disabled_test_variants1 = []
    disabled_test_variants2 = [('',)]
    disabled_test_variants3 = set()
    disabled_test_variants4 = set([('', '')])
    last_updated_time = datetime(2019, 6, 28, 0, 0, 0)

    test1 = LuciTest.Create(luci_project, normalized_step_name,
                            normalized_test_name1, disabled_test_variants1,
                            last_updated_time)
    test2 = LuciTest.Create(luci_project, normalized_step_name,
                            normalized_test_name2, disabled_test_variants2,
                            last_updated_time)
    test3 = LuciTest.Create(luci_project, normalized_step_name,
                            normalized_test_name3, disabled_test_variants3,
                            last_updated_time)
    test4 = LuciTest.Create(luci_project, normalized_step_name,
                            normalized_test_name4, disabled_test_variants4,
                            last_updated_time)
    test1.put()
    test2.put()
    test3.put()
    test4.put()

    fetched_tests = LuciTest.query().fetch()
    self.assertEqual(4, len(fetched_tests))
    self.assertIn(test1, fetched_tests)
    self.assertIn(test2, fetched_tests)
    self.assertIn(test3, fetched_tests)
    self.assertIn(test4, fetched_tests)

  def testCreateInvalidDisabledVariants(self):
    luci_project = 'luci_project'
    normalized_step_name = 'normalized_step'
    normalized_test_name = 'normalized_test'
    disabled_test_variants1 = 999
    disabled_test_variants2 = [tuple()]
    disabled_test_variants3 = set([999])
    disabled_test_variants4 = [('',), ('', 999)]
    last_updated_time = datetime(2019, 6, 28, 0, 0, 0)

    with self.assertRaises(TypeError):
      LuciTest.Create(luci_project, normalized_step_name, normalized_test_name,
                      disabled_test_variants1, last_updated_time)
    with self.assertRaises(TypeError):
      LuciTest.Create(luci_project, normalized_step_name, normalized_test_name,
                      disabled_test_variants2, last_updated_time)
    with self.assertRaises(TypeError):
      LuciTest.Create(luci_project, normalized_step_name, normalized_test_name,
                      disabled_test_variants3, last_updated_time)
    with self.assertRaises(TypeError):
      LuciTest.Create(luci_project, normalized_step_name, normalized_test_name,
                      disabled_test_variants4, last_updated_time)

  def testCreateToAndFromBaseClass(self):
    luci_project = 'luci_project'
    normalized_step_name = 'normalized_step'
    normalized_test_name1 = 'normalized_test1'
    normalized_test_name2 = 'normalized_test2'
    disabled_test_variants1 = set()
    disabled_test_variants2 = []
    last_updated_time = datetime(2019, 6, 28, 0, 0, 0)

    test1 = LuciTest.Create(
        luci_project=luci_project,
        normalized_step_name=normalized_step_name,
        normalized_test_name=normalized_test_name1,
        disabled_test_variants=disabled_test_variants1,
        last_updated_time=last_updated_time)

    test2 = LuciTest.Create(
        luci_project=luci_project,
        normalized_step_name=normalized_step_name,
        normalized_test_name=normalized_test_name2,
        disabled_test_variants=disabled_test_variants2,
        last_updated_time=last_updated_time)

    test1.put()
    test2.put()

    fetched_tests = LuciTest.query().fetch()
    for test in fetched_tests:
      self.assertIsInstance(test.disabled_test_variants, set)

  def testDisabled(self):
    luci_project = 'luci_project'
    normalized_step_name = 'normalized_step'
    normalized_test_name = 'normalized_test'
    disabled_test_variants = set()
    last_updated_time = datetime(2019, 6, 28, 0, 0, 0)

    test = LuciTest.Create(
        luci_project=luci_project,
        normalized_step_name=normalized_step_name,
        normalized_test_name=normalized_test_name,
        disabled_test_variants=disabled_test_variants,
        last_updated_time=last_updated_time)
    self.assertFalse(test.disabled)

    test.disabled_test_variants.add(('disabled_test_variant',))
    self.assertTrue(test.disabled)
