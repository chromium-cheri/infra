# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import re
import unittest

import bs4

import crawler_utils


class CrawlerUtilsTest(unittest.TestCase):
  def test_normalize_path(self):
    test_cases = [
        ('1234', '1234/index.html'),
        ('/1234', '1234/index.html'),
        ('/1234/', '1234/index.html'),
        ('1234/bar/baz', '1234/bar/baz'),
        ('/1234/bar/baz', '1234/bar/baz'),
        ('/1234/bar/baz/', '1234/bar/baz/index.html'),
    ]
    for path, expected in test_cases:
      self.assertEqual(expected, crawler_utils.normalize_path(path))

  def test_get_issue_from_path(self):
    test_cases = [
      ('/1234', '1234'),
      ('/1234/', '1234'),
      ('/1234/foo/bar/baz', '1234'),
    ]
    for path, expected in test_cases:
      self.assertEqual(expected, crawler_utils.get_issue_from_path(path))

  def test_remove_until_pipe(self):
    html = bs4.BeautifulSoup(
        '<html><body>'
        ' <b>Ok</b>'
        ' | <p>Deleted</p> <a>Element</a> <p>Deleted</p> Also deleted |'
        ' <b>Ok too</b>'
        '</body></html>', features='lxml')
    el = html.find('a')
    crawler_utils._remove_until_pipe(el)
    self.assertEqual(
        '<html><body>'
        ' <b>Ok</b><b>Ok too</b>'
        '</body></html>',
        str(html))


class DecomposeUncrawledElementsTest(unittest.TestCase):
  def test_decompose_links_until_pipe(self):
    html = bs4.BeautifulSoup(
        '<html><body>'
        '<div>'
        ' <b>Ok</b> | <a>Sign in</a>'
        '</div>'
        '<div>'
        ' (Skipping 10k lines...) <a>Expand 10 before</a> | <a>Expand all</a>'
        ' | <a>Expand 10 after</a>'
        '</div>'
        '<div>'
        ' <a>View unified diff</a> | <a>Download patch</a>'
        '</div>'
        '<div>'
        ' Left: <a>Side by side diff</a> | <a>Download</a>'
        '</div>'
        '</body></html>', features='lxml')
    crawler_utils.decompose_uncrawled_elements(html)
    self.assertEqual(
        '<html><body>'
        '<div>'
        ' <b>Ok</b>'
        '</div>'
        '<div><a>Expand all</a></div>'
        '<div>'
        ' <a>View unified diff</a>'
        '</div>'
        '<div>'
        ' Left: <a>Side by side diff</a>'
        '</div>'
        '</body></html>',
        str(html))

  def test_decompose_uncrawled_links(self):


if __name__ == '__main__':
  unittest.main()
