#!/usr/bin/env vpython3
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import os
import unittest
from unittest import mock

import pull_current_mesa_drivers as pcmd


class RequestsMockingUnittest(unittest.TestCase):

  def setUp(self):
    self._get_patcher = mock.patch.object(pcmd.requests, 'get')
    self._get_mock = self._get_patcher.start()
    self.addCleanup(self._get_patcher.stop)

  def _set_html(self, html_content) -> None:
    self._get_mock.return_value = mock.Mock(status_code=200, text=html_content)


class GetHtmlUnittest(RequestsMockingUnittest):

  def test_success(self):
    """Tests the happy path/success case when getting HTML."""
    self._set_html('foo')
    self.assertEqual(pcmd._get_html('foo.com'), 'foo')

  def test_non_okay_status_code(self):
    """Tests behavior when a non-OK status code is reported."""
    self._get_mock.return_value = mock.Mock(status_code=404, text='error')
    with self.assertRaisesRegex(
        RuntimeError,
        'Got non-OK response code 404 getting foo.com. Response text: error'):
      pcmd._get_html('foo.com')


class GetMostRecentReleaseUnittest(RequestsMockingUnittest):

  def test_success(self):
    """Tests the happy path/success case when getting the download info."""
    html = """\
<body>
<section id="release-notes">
  <ul>
    <li>
      <span class="doc">2.0.0 release notes</span>
    </li>
    <li>
      <span class="doc">1.0.0 release notes</span>
    </li>
  </ul>
</section>
</body>
"""
    self._set_html(html)
    soup = pcmd._get_soup('foo.com')
    version = pcmd._get_most_recent_release(soup)
    self.assertEqual(version, '2.0.0')

  def test_no_release_notes_section(self):
    """Tests behavior when no release notes section is found."""
    html = """\
<body>
<section id="release">
  <ul>
    <li>
      <span class="doc">2.0.0 release notes</span>
    </li>
    <li>
      <span class="doc">1.0.0 release notes</span>
    </li>
  </ul>
</section>
</body>
"""
    self._set_html(html)
    soup = pcmd._get_soup('foo.com')
    with self.assertRaisesRegex(RuntimeError,
                                'Unable to find the release notes list'):
      pcmd._get_most_recent_release(soup)

  def test_multiple_release_notes_sections(self):
    """Tests behavior when multiple release notes sections are found."""
    html = """\
<body>
<section id="release-notes">
  <ul>
    <li>
      <span class="doc">2.0.0 release notes</span>
    </li>
    <li>
      <span class="doc">1.0.0 release notes</span>
    </li>
  </ul>
</section>
<section id="release-notes">
  <ul>
    <li>
      <span class="doc">4.0.0 release notes</span>
    </li>
    <li>
      <span class="doc">3.0.0 release notes</span>
    </li>
  </ul>
</section>
</body>
"""
    self._set_html(html)
    soup = pcmd._get_soup('foo.com')
    with self.assertRaisesRegex(RuntimeError,
                                'Found 2 release notes tags, expected 1'):
      pcmd._get_most_recent_release(soup)

  def test_no_list_items(self):
    """Tests behavior when no release notes list items are found."""
    html = """\
<body>
<section id="release-notes">
  <ul>
    <li>
    </li>
    <li>
      <span class="d">1.0.0 release notes</span>
    </li>
  </ul>
</section>
</body>
"""
    self._set_html(html)
    soup = pcmd._get_soup('foo.com')
    with self.assertRaisesRegex(RuntimeError,
                                'Did not find any release notes list items'):
      pcmd._get_most_recent_release(soup)

  def test_invalid_driver_version(self):
    """Tests behavior when no valid driver version can be extracted."""
    html_contents = [
        """\
<body>
<section id="release-notes">
  <ul>
    <li>
      <span class="doc">2.0 release notes</span>
    </li>
</section>
</body>
""",
        """\
<body>
<section id="release-notes">
  <ul>
    <li>
      <span class="doc">2.0.0.0 release notes</span>
    </li>
</section>
</body>
""",
        """\
<body>
<section id="release-notes">
  <ul>
    <li>
      <span class="doc">2.0.0</span>
    </li>
</section>
</body>
""",
        """\
<body>
<section id="release-notes">
  <ul>
    <li>
      <span class="doc">2.0.0release notes</span>
    </li>
</section>
</body>
""",
    ]
    for html in html_contents:
      self._set_html(html)
      soup = pcmd._get_soup('foo.com')
      with self.assertRaisesRegex(RuntimeError,
                                  'Unable to extract driver version from '):
        pcmd._get_most_recent_release(soup)


class CmdLatestVersionUnittest(RequestsMockingUnittest):

  def test_success(self):
    """Tests the happy path/success case when getting the latest version."""
    html = """\
<body>
<section id="release-notes">
  <ul>
    <li>
      <span class="doc">2.0.0 release notes</span>
    </li>
    <li>
      <span class="doc">1.0.0 release notes</span>
    </li>
  </ul>
</section>
</body>
"""
    self._set_html(html)
    pcmd.cmd_get_latest_version()


class CmdGetUrlUnittest(RequestsMockingUnittest):

  @mock.patch.dict(os.environ, {'_3PP_VERSION': '2.0.0'}, clear=True)
  def test_success(self):
    """Tests the happy path/success case when getting the download URL."""
    pcmd.cmd_get_url()

  @mock.patch.dict(os.environ, {}, clear=True)
  def test_no_3pp_version(self):
    """Tests behavior when no _3PP_VERSION is set."""
    with self.assertRaisesRegex(
        RuntimeError, 'get_url command requires _3PP_VERSION to be set'):
      pcmd.cmd_get_url()


if __name__ == '__main__':
  unittest.main()
