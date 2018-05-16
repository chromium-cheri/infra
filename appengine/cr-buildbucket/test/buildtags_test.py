# Copyright 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import unittest

import buildtags
import errors


class BuildAddressTests(unittest.TestCase):
  def test_parse_build_address_success(self):
    self.assertEqual(
        buildtags.parse_build_address('luci.chromium.try/linux-rel/2'),
        ('luci.chromium.try', 'linux-rel', 2))

  def test_parse_build_address_invalid_number_of_slashes(self):
    with self.assertRaises(ValueError):
      buildtags.parse_build_address('foo')

  def test_parse_build_address_invalid_build_number(self):
    with self.assertRaises(ValueError):
      buildtags.parse_build_address('a/b/c')


class BuildsetTests(unittest.TestCase):
  def test_gitiles(self):
    buildtags.validate_build_set(
        'commit/gitiles/chromium.googlesource.com/chromium/src/+/'
        'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa')

  def test_gerrit(self):
    buildtags.validate_build_set(
        'patch/gerrit/chromium-review.googlesource.com/123/456')

  def test_invalid(self):
    bad = [
        ('commit/gitiles/chromium.googlesource.com/a/chromium/src/+/'
         'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa'),
        ('commit/gitiles/chromium.googlesource.com/chromium/src.git/+/'
         'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa'),
        'commit/gitiles/chromium.googlesource.com/chromium/src.git/+/aaaaaaaa',
        'patch/gerrit/chromium-review.googlesource.com/aa/bb',
    ]
    for bs in bad:
      with self.assertRaises(errors.InvalidInputError):
        buildtags.validate_build_set(bs)


class ValidateTagsTests(unittest.TestCase):
  def test_tags_none(self):
    self.assertIsNone(buildtags.validate_tags(None, 'search'))

  def test_tags_nonlist(self):
    with self.assertRaises(errors.InvalidInputError):
      buildtags.validate_tags('tag:value', 'search')

  def test_tags_nonstring(self):
    with self.assertRaises(errors.InvalidInputError):
      buildtags.validate_tags(['tag:value', 123456], 'search')

  def test_tags_no_colon(self):
    with self.assertRaises(errors.InvalidInputError):
      buildtags.validate_tags(['tag,value'], 'search')

  def test_tags_build_address(self):
    with self.assertRaises(errors.InvalidInputError):
      buildtags.validate_tags(['build_address:1'], 'new')
    with self.assertRaises(errors.InvalidInputError):
      buildtags.validate_tags(['build_address:1'], 'append')

  def test_tags_append_builder(self):
    with self.assertRaises(errors.InvalidInputError):
      buildtags.validate_tags(['builder:1'], 'append')

  def test_tags_no_key(self):
    with self.assertRaises(errors.InvalidInputError):
      buildtags.validate_tags([':'], 'search')
