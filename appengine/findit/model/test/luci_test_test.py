# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from gae_libs.testcase import TestCase
from model.luci_test import LuciTest


class LuciTestTest(TestCase):

  def testCreateValidDisabledVariants(self):
    normalized_step_name = 'normalized_step'
    normalized_test_name = 'normalized_test'
    disabled_variants = set()

    test_default_values = LuciTest.Create(
        normalized_step_name, normalized_test_name, disabled_variants)
    test_assign_values = LuciTest.Create(
        normalized_step_name=normalized_step_name,
        normalized_test_name=normalized_test_name,
        disabled_variants={('variant1',), ('variant2,')},
        luci_project='luci_project')
    test_default_values.put()
    test_assign_values.put()

    fetched_tests = LuciTest.query().fetch()
    self.assertEqual(2, len(fetched_tests))
    self.assertIn(test_default_values, fetched_tests)
    self.assertIn(test_assign_values, fetched_tests)

  def testCreateInvalidDisabledVariants(self):
    normalized_step_name = 'normalized_step'
    normalized_test_name = 'normalized_test'
    disabled_variants = 999

    with self.assertRaises(TypeError):
      LuciTest.Create(normalized_step_name, normalized_test_name,
                      disabled_variants)

  def testDisabled(self):
    normalized_step_name = 'normalized_step'
    normalized_test_name = 'normalized_test'
    disabled_variants = set()

    test = LuciTest.Create(
        normalized_step_name=normalized_step_name,
        normalized_test_name=normalized_test_name,
        disabled_variants=disabled_variants)
    self.assertFalse(test.disabled)

    test.disabled_variants.add(('disabled_variant',))
    self.assertTrue(test.disabled)

  def testGet(self):
    normalized_step_name = 'normalized_step'
    normalized_test_name = 'normalized_test'
    disabled_variants = set()

    test = LuciTest.Create(
        normalized_step_name=normalized_step_name,
        normalized_test_name=normalized_test_name,
        disabled_variants=disabled_variants)
    test.put()

    retrieved_test = LuciTest.Get(normalized_step_name, normalized_test_name)
    self.assertIsNotNone(retrieved_test)
    self.assertEqual(normalized_test_name, retrieved_test.normalized_test_name)
    self.assertEqual(normalized_step_name, retrieved_test.normalized_step_name)
    self.assertEqual(disabled_variants, retrieved_test.disabled_variants)
