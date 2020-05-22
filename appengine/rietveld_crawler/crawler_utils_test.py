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
        ('static/script.js', 'static/script.js'),
        ('/static/style.css', 'static/style.css'),
    ]
    for path, expected in test_cases:
      self.assertEqual(expected, crawler_utils.normalize_path(path))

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
        ('<a href="/search?project=webrtc">webrtc</a>', 'webrtc'),
        ('<a href="/user/johndoe">John Doe</a>', 'John Doe'),
        ('<a href="javascript:foo()">Expand 10 before</a>', ''),
        ('<a href="javascript:foo()">Expand 10 after</a>', ''),
        ('<div>Removed <a href="/download/foo/bar">here</a></div>', ''),
        ('<div>Publish <a href="/1234/publish">here<a></div>', ''),
        ('<a href="/search">Open issues</a>', ''),

        ('<a href="javascript:foo()">Expand all</a>',
         '<a href="javascript:foo()">Expand all</a>'),
        ('<a href="/foo/bar/publish">foo/bar</a>',
         '<a href="/foo/bar/publish">foo/bar</a>'),
        ('<a href="/foo/bar/publish">foo/bar</a>',
         '<a href="/foo/bar/publish">foo/bar</a>'),
        ('<a href="https://www.example.com/foo/bar">example</a>',
         '<a href="https://www.example.com/foo/bar">example</a>'),
    ]
    for link, expected in test_cases:
      html = bs4.BeautifulSoup(link, features='lxml')
      crawler_utils._process_link(html.find('a'))
      self.assertEqual(
          f'<html><body>{expected}</body></html>', str(html))

  def _test_decompose_on_page(self, page):
    self.maxDiff = None
    with open(os.path.join('test_pages', page)) as f:
      html = f.read()
    with open(os.path.join('decomposed_pages', page)) as f:
      expected = f.read()
    html = crawler_utils._decompose_uncrawled_elements(html)
    self.assertEqual(
        str(bs4.BeautifulSoup(expected, features='lxml')).splitlines(),
        str(bs4.BeautifulSoup(html, features='lxml')).splitlines(),
        page)

  def test_decompose_uncrawled_elements_from_real_pages(self):
    self._test_decompose_on_page('chromium-expand-patchset-xhr.html')
    self._test_decompose_on_page('chromium-issue-page.html')
    self._test_decompose_on_page('chromium-patchset-delta.html')
    self._test_decompose_on_page('chromium-side-by-side-diff.html')
    self._test_decompose_on_page('chromium-unified-diff.html')
    self._test_decompose_on_page('webrtc-expand-patchset-xhr.html')
    self._test_decompose_on_page('webrtc-issue-page.html')
    self._test_decompose_on_page('webrtc-patchset-delta.html')
    self._test_decompose_on_page('webrtc-side-by-side-diff.html')
    self._test_decompose_on_page('webrtc-unified-diff.html')

  def test_extract_links(self):
    html = (
        '<html><body>'
        '<script>var skipped_lines_url = (\'skipped_lines_url/\');</script>'
        '<a href="javascript:M_expandSkipped(11, 48, \'a\', 10)">Expand all</a>'
        '<a onclick="M_toggleSectionForPS(\'52579004\', \'40001\')">#</a>'
        '<a href="/1234/foo/bar">foo/bar</a>'
        '<a href="/1234/foo/bar">foo/bar</a>'
        '<a href="/1234/foo/bar/baz">foo/bar/baz</a>'
        '<a href="/foo/bar/foo">foo/bar/foo</a>'
        '<a href="/5678/deadbeef">deadbeef</a>'
        '<script src="/static/script.js"></script>'
        '<link type="text/css" rel="stylesheet" href="/static/styles.css">'
        '<img src="/static/closedtriangle.gif">'
        '<a href="javascript:M_myAwesomeFunction(11, 48)">run it!</a>'
        '<a onclick="M_doSomething(\'foo\', \'bar\')">#</a>'
        '<script src="https://example.com/script.js"></script>'
        '<link type="text/css" href="https://example.com/foo.css">'
        '<img src="https://example.com/image.png">'
        '</html></body>')
    self.assertEqual(
        {'/1234/foo/bar',
         '/1234/foo/bar/baz',
         '/5678/deadbeef',
         '/static/script.js',
         '/static/closedtriangle.gif',
         '/52579004/patchset/40001',
         '/static/styles.css',
         'skipped_lines_url/11/48/a/80/8'},
        crawler_utils.extract_links(html))

  def _test_extract_links_on_page(self, page):
    with open(os.path.join('test_pages', page)) as f:
      html = f.read()
    with open(os.path.join('extracted_links', page + '.txt')) as f:
      expected = set(f.read().splitlines())
    self.assertEqual(expected, crawler_utils.extract_links(html), page)

  def test_extract_links_from_real_pages(self):
    self._test_extract_links_on_page('chromium-expand-patchset-xhr.html')
    self._test_extract_links_on_page('chromium-issue-page.html')
    self._test_extract_links_on_page('chromium-patchset-delta.html')
    self._test_extract_links_on_page('chromium-side-by-side-diff.html')
    self._test_extract_links_on_page('chromium-unified-diff.html')
    self._test_extract_links_on_page('webrtc-expand-patchset-xhr.html')
    self._test_extract_links_on_page('webrtc-issue-page.html')
    self._test_extract_links_on_page('webrtc-patchset-delta.html')
    self._test_extract_links_on_page('webrtc-side-by-side-diff.html')
    self._test_extract_links_on_page('webrtc-unified-diff.html')


if __name__ == '__main__':
  unittest.main()
