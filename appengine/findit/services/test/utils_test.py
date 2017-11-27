# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from testing_utils import testing

from services import utils


class UtilsTest(testing.AppengineTestCase):

  def testDictsAreEqual(self):
    self.assertTrue(utils.DictsAreEqual(None, None))
    self.assertTrue(utils.DictsAreEqual({}, {}))
    self.assertTrue(utils.DictsAreEqual({'a': 1}, {'a': 1}))
    self.assertTrue(
        utils.DictsAreEqual({
            'a': 1
        }, {'a': 1,
            'b': 2}, exclude_keys=['b']))
    self.assertTrue(
        utils.DictsAreEqual(
            {
                'a': 1,
                'b': 1
            }, {'a': 1,
                'b': 2}, exclude_keys=['b']))
    self.assertTrue(utils.DictsAreEqual({'a': 1}, {}, exclude_keys=['a']))
    self.assertFalse(utils.DictsAreEqual({'a': 1}, {'a': 2}))
    self.assertFalse(utils.DictsAreEqual({'a': 1, 'b': 2}, {'a': 1}))
    self.assertFalse(utils.DictsAreEqual({'a': 1}, {'a': 1, 'b': 2}))
    self.assertFalse(utils.DictsAreEqual(None, {'a': 1}))
