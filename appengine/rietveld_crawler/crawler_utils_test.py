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

  def test_should_crawl(self):
    test_cases = [
        ('/1234', True),
        ('/1234/', True),
        ('/1234/foo/bar', True),
        ('/static/foo/bar', True),
        ('https://domain/1234', True),
        ('https://domain/1234/', True),
        ('https://domain/1234/foo/bar', True),
        ('https://domain/static/foo/bar', True),

        ('/5678/foo/bar', False),
        ('/download/foo/bar', False),
        ('https://domain/5678/foo/bar', False),
        ('https://example.com/1234', False),
        ('https://example.com/static/foo/bar', False),
    ]
    for link, expected in test_cases:
      self.assertEqual(
          expected, crawler_utils._should_crawl(link, 'domain', '1234'), link)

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

  def test_process_link(self):
    test_cases = [
        ('<a href="/search?project=webrtc">webrtc</a>', True, False),
        ('<a href="/search?open=true">Open issues</a>', True, False),
        ('<a href="javascript:foo()">Expand 10 before</a>', True, False),
        ('<a href="javascript:foo()">Expand 10 after</a>', True, False),
        ('<a href="/download/foo/bar">Download</a>', True, True),
        ('<a href="/foo/bar">Foo/bar</a>', True, False),
        ('<a href="https://www.example.com/foo/bar">example</a>', True, False),
        ('<a href="https://domain/foo/bar">domain</a>', True, False),

        ('<a href="/1234/foo/bar">foo/bar</a>', False, False),
        ('<a href="/static/foo.js">foo.js</a>', False, False),
        ('<a href="javascript:foo()">Expand all</a>', False, False),
        ('<a href="https://domain/1234">1234</a>', False, False),
        ('<a href="https://domain/static/foo.css">foo.css</a>', False, False),
    ]
    for link, decomposed, parent_decomposed in test_cases:
      html = bs4.BeautifulSoup('<div>' + link + '</div>', features='lxml')
      a = html.find('a')
      div = a.parent
      crawler_utils._process_link(a, 'domain', '1234')
      self.assertEqual(decomposed, a.decomposed, link)
      self.assertEqual(parent_decomposed, div.decomposed, link)

  def test_decomposed_uncrawled_elements_decompose_patch_column(self):
    html = bs4.BeautifulSoup(
        '<html><body>'
        '<table>'
        '<tr><th>Foo</th><th>Patch</th></tr>'
        '<tr><td>foo 1</td><td><a href="/download/1">download</td></tr>'
        '<tr><td>foo 2</td><td><a href="/download/2">download</td></tr>'
        '</table>'
        '</body></html>', features='lxml')
    crawler_utils.decompose_uncrawled_elements(html, 'domain', '1234')
    self.assertEqual(
        '<html><body>'
        '<table>'
        '<tr><th>Foo</th></tr>'
        '<tr><td>foo 1</td></tr>'
        '<tr><td>foo 2</td></tr>'
        '</table>'
        '</body></html>',
        str(html))


if __name__ == '__main__':
  unittest.main()
