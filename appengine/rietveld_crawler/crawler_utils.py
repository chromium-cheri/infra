# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import re
import urllib.parse


_SKIPPED_LINES_URL_RE = re.compile(r"\bvar skipped_lines_url = \('(.+)'\);")
_EXPAND_SKIPPED_RE = re.compile(
    r"\bM_expandSkipped\((\d+), (\d+), 'a', (\d+)\)$")
_TOGGLE_SECTION_RE = re.compile(r"\bM_toggleSectionForPS\('(\d+)', '(\d+)'\)$")
_CLOSE_STAR_ISSUE_RE = re.compile(r"^issue-(close|star)-\d+")
_ISSUE_PUBLISH_RE = re.compile(r"^/\d+/publish")
_ISSUE_OR_STATIC_RE = re.compile(r"^/(\d+|static)/")
_TRYJOB_ID_RE = re.compile(r"^tryjobdiv")

_REMOVED_LINKS = (
    'Expand 10 before',
    'Expand 10 after',
)
_REMOVED_CLASSES = (
    # Counter in gray at the top right corner.
    'counter',
    # Links to Rietveld version and RSS feeds.
    'extra',
    # Issues (see mainmenu2) and Search headers.
    'mainmenu',
    # Links to issue list pages (My Issues, Starred, Open, Closed, All).
    'mainmenu2',
    # Link to reply to an issue.
    'message-actions',
)


def normalize_path(path):
  path = path.lstrip('/')
  if path.isdigit():
    path += '/index.html'
  if path.endswith('/'):
    path += 'index.html'
  return path


def _remove_until_pipe(el):
  """Remove the element and all its siblings, up to a textual pipe separator."""
  for siblings in el.next_siblings, el.previous_siblings:
    siblings = list(siblings)
    for sibling in list(siblings):
      sibling.replace_with('')
      if '|' in str(sibling):
        break
  el.decompose()


def _process_link(el):
  if el.decomposed:
    return

  href = el.get('href', '')

  # Targets the project name in the left column that links to a search page.
  # Remove link and keep project.
  if href.startswith('/search?project='):
    el.replace_with_children()

  # Replace user links with user names.
  if href.startswith('/user/'):
    el.replace_with_children()

  # Remove some javascript links whose functionality won't be supported.
  if el.string in _REMOVED_LINKS:
    _remove_until_pipe(el)

  # Remove links to download patchsets and file patches from the main issue
  # page.
  if href.startswith('/download/'):
    el.parent.decompose()

  # Remove links to publish issue comments.
  if _ISSUE_PUBLISH_RE.match(href):
    el.parent.decompose()

  # Remove all search links.
  if href.startswith('/search'):
    el.decompose()


def decompose_uncrawled_elements(html):
  # Remove links on the top right to settings, help, sign out, etc.
  el = html.find('a', {'href': '/settings'})
  if el:
    el.parent.replace_with(el.parent.find('div'))

  # Remove all links to pages that won't be crawled, or javascript links to
  # functionality that won't be supported.
  for el in html.find_all('a'):
    _process_link(el)

  # Remove links to diffs between patch sets. A lot of these links don't work
  # and return 500.
  for el in html.find_all('tr', {'name': 'patch'}):
    el.find_all('td')[4].decompose()

  # Remove the `Patch` and `Delta from patch set` column headers on the main
  # issue page. The download patches columens were deleted by _process_links,
  # and the patch set delta columns were deleted above.
  for el in html.find_all('th', text=('Patch', 'Delta from patch set')):
    el.decompose()

  for el in html.find_all(
      'span', text='Draft comments are only viewable by you.'):
    el.decompose()

  # Remove close and star issue icons.
  for el in html.find_all('span', {'id': _CLOSE_STAR_ISSUE_RE}):
    el.decompose()

  for el in html.find_all('link', {'type': 'application/atom+xml'}):
    el.decompose()

  # See definition of _REMOVED_CLASSES.
  for el in html.find_all('div', {'class': _REMOVED_CLASSES}):
    el.decompose()

  # Remove links to select tryjobs.
  for el in html.find_all('div', {'id': _TRYJOB_ID_RE}):
    el.decompose()

  # Targets inputs to adjust context size, column width and indentation on
  # side-by-side diff view, which won't be supported on the static site.
  # Can't remove because it's used by JS code, so we hide it instead.
  for el in html.find_all('input', {'value': 'Adjust View'}):
    el.parent['hidden'] = None


def extract_links(html):
  links = set()
  m = _SKIPPED_LINES_URL_RE.search(str(html))
  skipped_lines_url = m[1] if m else None

  for el in html.find_all('a'):
    # Extract target of XHR request made when clicking "Expand all" in diff
    # view.
    href = el.get('href')
    if skipped_lines_url and href:
      m = _EXPAND_SKIPPED_RE.search(href)
      if m:
        links.add(f'{skipped_lines_url}{m[1]}/{m[2]}/a/80/8')
    # Extract target of XHR request made when clicking on a collapsed patchset
    # on the main issue page.
    onclick = el.get('onclick')
    if onclick:
      m = _TOGGLE_SECTION_RE.search(onclick)
      if m:
        links.add(f'/{m[1]}/patchset/{m[2]}')

  # Links to pages that start with /<issue-number>/ or /static/.
  for el in html.find_all(['a', 'link'], {'href': _ISSUE_OR_STATIC_RE}):
    assert 'tarball' not in el['href'], el
    links.add(el['href'])
  for el in html.find_all(['img', 'script'], {'src': _ISSUE_OR_STATIC_RE}):
    links.add(el['src'])

  return set(urllib.parse.urlparse(link).path for link in links)
