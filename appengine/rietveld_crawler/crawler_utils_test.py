# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import os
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
        ('<a href="javascript:foo()">Expand 10 before</a>', True, False),
        ('<a href="javascript:foo()">Expand 10 after</a>', True, False),
        ('<a href="/download/foo/bar">Download</a>', True, True),
        ('<a href="/1234/publish">Publish comments</a>', True, True),

        ('<a href="/search?open=true">Open issues</a>', True, False),
        ('<a href="/search?project=webrtc">webrtc</a>', True, False),
        ('<a href="/1234/foo/bar">foo/bar</a>', False, False),
        ('<a href="/static/foo.js">foo.js</a>', False, False),
        ('<a href="javascript:foo()">Expand all</a>', False, False),
        ('<a href="https://domain/1234">1234</a>', False, False),
        ('<a href="https://domain/static/foo.css">foo.css</a>', False, False),
        ('<a href="/foo/bar">Foo/bar</a>', False, False),
        ('<a href="https://www.example.com/foo/bar">example</a>', False, False),
        ('<a href="https://domain/foo/bar">domain</a>', False, False),
    ]
    for link, decomposed, parent_decomposed in test_cases:
      html = bs4.BeautifulSoup('<div>' + link + '</div>', features='lxml')
      a = html.find('a')
      div = a.parent
      crawler_utils._process_link(a, '1234')
      self.assertEqual(decomposed, a.decomposed, link)
      self.assertEqual(parent_decomposed, div.decomposed, link)

  def _test_decompose_on_page(self, page, issue):
    with open(os.path.join('test_pages', page)) as f:
      html = bs4.BeautifulSoup(f.read(), features='lxml')
    with open(os.path.join('decomposed_pages', page)) as f:
      expected = f.read()
    crawler_utils.decompose_uncrawled_elements(html, issue)
    self.assertEqual(expected, str(html))

  def _generate_decomposed_page(self, page, issue):
    with open(os.path.join('test_pages', page)) as f:
      html = bs4.BeautifulSoup(f.read(), features='lxml')
    crawler_utils.decompose_uncrawled_elements(html, issue)
    with open(os.path.join('decomposed_pages', page), 'w') as f:
      f.write(str(html))

  def test_decompose_uncrawled_elements_chromium_issue_page(self):
    self._generate_decomposed_page(
        'chromium-issue-page.html', '2996643002')
    self._test_decompose_on_page(
        'chromium-issue-page.html', '2996643002')

  def test_decompose_uncrawled_elements_side_by_side_diff(self):
    self._generate_decomposed_page(
        'chromium-side-by-side-diff.html', '2996643002')
    self._test_decompose_on_page(
        'chromium-side-by-side-diff.html', '2996643002')

  def test_decompose_uncrawled_elements_unified_diff(self):
    self._generate_decomposed_page(
        'chromium-unified-diff.html', '2996643002')
    self._test_decompose_on_page(
        'chromium-unified-diff.html', '2996643002')

  def test_decompose_uncrawled_webrtc_issue_page(self):
    self._generate_decomposed_page(
        'webrtc-issue-page.html', '52579004')
    self._test_decompose_on_page(
        'webrtc-issue-page.html', '52579004')


if __name__ == '__main__':
  unittest.main()
