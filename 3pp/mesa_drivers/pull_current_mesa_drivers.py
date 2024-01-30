#!/usr/bin/env vpython3
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Pulls the most recent Linux Mesa drivers and uploads them to CIPD.

This is done by finding the most recent version via the release notes and
generating the corresponding download link for the Mesa archives.
"""

import argparse
import json
import os
import posixpath
import re
import sys

import bs4
import requests

BASE_ARCHIVE_URL = 'https://archive.mesa3d.org'
RELEASE_NOTES_URL = 'https://docs.mesa3d.org/relnotes.html'

# Extracts the version number from strings such as "1.2.3 release notes"
VERSION_REGEX = re.compile(r'^\s*(\d+\.\d+\.\d+)\s+.*$')


def _get_html(url: str) -> str:
  """Gets the HTML response from a URL.

  Args:
    url: A string containing the URL to GET.

  Returns:
    A string containing the HTML response.
  """
  r = requests.get(url)
  if r.status_code != requests.codes.ok:
    raise RuntimeError(
        f'Got non-OK response code {r.status_code} getting {url}. Response '
        f'text: {r.text}')
  return r.text


def _get_soup(url: str) -> bs4.BeautifulSoup:
  html = _get_html(url)
  return bs4.BeautifulSoup(html, 'html.parser')


def _get_most_recent_release(soup: bs4.BeautifulSoup) -> str:
  """Extracts the most recent Mesa release from the release notes.

  Args:
    soup: A BeautifulSoup object made from the release notes page HTML.

  Returns:
    A string containing the most recent driver release version.
  """
  release_notes = soup.find_all('section', id='release-notes')
  if not release_notes:
    raise RuntimeError('Unable to find the release notes list.')
  if len(release_notes) > 1:
    raise RuntimeError(
        f'Found {len(release_notes)} release notes tags, expected 1')

  release_notes = release_notes[0]
  releases = release_notes.find_all('span', attrs={'class': 'doc'})
  if not releases:
    raise RuntimeError('Did not find any release notes list items')

  # The first release entry should be the most recent.
  latest_release = releases[0]
  release_string = latest_release.string
  match = VERSION_REGEX.match(release_string)
  if not match:
    raise RuntimeError(
        f'Unable to extract driver version from {release_string}')
  return match.group(1)


def cmd_get_latest_version() -> None:
  soup = _get_soup(RELEASE_NOTES_URL)
  version = _get_most_recent_release(soup)
  print(version)


def cmd_get_url() -> None:
  requested_driver_version = os.environ.get('_3PP_VERSION')
  if not requested_driver_version:
    raise RuntimeError('get_url command requires _3PP_VERSION to be set')
  download_url = posixpath.join(BASE_ARCHIVE_URL,
                                f'mesa-{requested_driver_version}.tar.xz')
  download_manifest = {
      'url': [download_url],
      'ext': '.tar.xz',
  }
  print(json.dumps(download_manifest))


def _parse_args() -> argparse.Namespace:
  parser = argparse.ArgumentParser()
  subparsers = parser.add_subparsers()

  get_latest_version_parser = subparsers.add_parser('latest')
  get_latest_version_parser.set_defaults(func=cmd_get_latest_version)

  get_url_parser = subparsers.add_parser('get_url')
  get_url_parser.set_defaults(func=cmd_get_url)

  # 'checkout' and 'verify' commands not supported.

  return parser.parse_args()


def main() -> int:
  args = _parse_args()
  args.func()
  return 0


if __name__ == '__main__':
  sys.exit(main())
