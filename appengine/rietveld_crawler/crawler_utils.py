# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import re
import urllib.parse

import bs4

import storage_utils
import thread_pool


_SKIPPED_LINES_URL_RE = re.compile(r"\bvar skipped_lines_url = \('(.+)'\);")
_EXPAND_SKIPPED_RE = re.compile(
    r"\bM_expandSkipped\((\d+), (\d+), 'a', (\d+)\)")
_TOGGLE_SECTION_RE = re.compile(r"\bM_toggleSectionForPS\('(\d+)', '(\d+)'\)")
_CLOSE_STAR_ISSUE_RE = re.compile(r"^issue-(close|star)-\d+")
_ISSUE_PUBLISH_RE = re.compile(r"^/\d+/publish")
_ISSUE_OR_STATIC_RE = re.compile(
    r"(?:href|src)=\"(/(?:\d+|static)/.*?)\"", re.DOTALL)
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


_TOP_RIGHT_LINKS_RE = re.compile(
    r'<div align="right">.*?(<div.*?</div>).*?</div>', re.DOTALL)
_TR_NAME_PATCH = re.compile(
    r'(<tr name="patch">.*?'
    + (r'<td.*?>.*?</td>.*?' * 4)
    + 'r)<td.*?>.*?</td>', re.DOTALL)

def _decompose_uncrawled_elements(content):
  # Remove links on the top right to settings, help, sign out, etc.
  content = _TOP_RIGHT_LINKS_RE.sub(r'\1', content)
  content = _TR_NAME_PATCH.sub(r'\1', content)

  html = bs4.BeautifulSoup(content, features='lxml')
  # Remove all links to pages that won't be crawled, or javascript links to
  # functionality that won't be supported.
  for el in html.find_all('a'):
    _process_link(el)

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

  return str(html)


def extract_links(body):
  links = set()

  m = _SKIPPED_LINES_URL_RE.search(body)
  if m:
    skipped_lines_url = m[1] if m else None
    for m in _EXPAND_SKIPPED_RE.finditer(body):
      links.add(f'{skipped_lines_url}{m[1]}/{m[2]}/a/80/8')

  for m in _TOGGLE_SECTION_RE.finditer(body):
    links.add(f'/{m[1]}/patchset/{m[2]}')

  # Links to pages that start with /<issue-number>/ or /static/.
  for m in _ISSUE_OR_STATIC_RE.finditer(body):
    links.add(m[1])

  return set(urllib.parse.urlparse(link).path for link in links)


def _process_page(path, content, content_type, private):
  content = _decompose_uncrawled_elements(content)

  storage_utils.upload_to_google_storage(
      path, content, content_type, private)


_THREAD_POOL = thread_pool.ThreadPool('process', 5, _process_page)


def process_page(path, content, content_type, private):
  _THREAD_POOL.add_task(path, content, content_type, private)
