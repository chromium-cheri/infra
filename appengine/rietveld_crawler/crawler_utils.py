# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import re


_SKIPPED_LINES_URL_RE = re.compile(r"\bvar skipped_lines_url = \('(.+)'\);'")
_EXPAND_SKIPPED_RE = re.compile(
    r"\bM_expandSkipped\((\d+), (\d+), 'a', (\d+)\)$")
_TOGGLE_SECTION_RE = re.compile(r"\bM_toggleSectionForPS\('(\d+)', '(\d+)'\)$")

_REMOVED_LINKS = (
    'Expand 10 before',
    'Expand 10 after',
)


def normalize_path(path):
  path = path.lstrip('/')
  if path.isdigit():
    path += '/index.html'
  if path.endswith('/'):
    path += 'index.html'
  return path


def get_issue_from_path(path):
  return path.split('/', 2)[1]


def _remove_until_pipe(el):
  """Remove the element and all its siblings, up to a textual pipe separator."""
  for siblings in el.next_siblings, el.previous_siblings:
    siblings = list(siblings)
    for sibling in list(siblings):
      sibling.replace_with('')
      if '|' in str(sibling):
        break
  el.decompose()


def _should_crawl(link, domain, issue):
  return (link.startswith(f'https://{domain}/{issue}')
          or link.startswith(f'/{issue}')
          or link.startswith('/static/'))


def _process_link(el, domain, issue):
  href = el.get('href', '')

  # Targets the project name in the left column that links to a search page.
  # Remove link and keep project.
  if href.startswith(('/search') and '?project' in href:
    el.replace_with_children()

  # Remove some javascript links whose functionality won't be supported.
  if el.string in _REMOVED_LINKS:
    _remove_until_pipe(el)

  # Remove links to download patchsets and file patches from the main issue
  # page.
  if href.startswith('/download/'):
    el.parent.decompose()

  # Remove links to diffs between patchsets. Some of the links are simply
  # broken.
  if href.startswith(f'/{issue}/diff2/'):
    el.parent.decompose()

  # Remove links to pages that will not be crawled. Javascript links are
  # preserved.
  if (not href.startswith('javascript:')
      or not _should_crawl(href, domain, issue)):
    el.decompose()


def decompose_uncrawled_elements(html, domain, issue):
  # Remove all links to pages that won't be crawled, or javascript links to
  # functionality that won't be supported.
  for el in html.find_all('a'):
    _process_link(el, domain, issue)

  # Remove the `Patch` and `Delta from patchset` columns headers on the main
  # issue page. The column rows were deleted above.
  for el in html.find_all('th', text=('Delta from patchset', 'Patch')):
    el.decompose()

  for el in html.find_all('link', type='application/atom+xml'):
    el.decompose()

  # Remove 'This is Rietveld' footer linking to unexisting Google Code page.
  for el in html.find_all('div', class_='extra'):
    if 'This is Rietveld' in el.text:
      el.decompose()

  # Remove links to search and issue list pages.
  for el in html.find_all('div', class_=('mainmenu', 'mainmenu2')):
    el.decompose()

  for el in html.find_all('span', class_='disabled',
                          string=re.compile(r'Can\'t')):
    _remove_until_pipe(el)

  # Targets inputs to adjust context size, column width and indentation on
  # side-by-side diff view, which won't be supported on the static site.
  # Can't remove because it's used by JS code, so we hide it instead.
  for el in html.find_all('input', value='Adjust View'):
    el.parent['hidden'] = None


def extract_links(domain, issue, html):
  skipped_lines_url = html.find(text=_SKIPPED_LINES_URL_RE)

  for el in html.find_all('a'):
    href = el.get('href')
    onclick = el.get('onclick')
    if skipped_lines_url and href:
      m = _EXPAND_SKIPPED_RE.search(href)
      if m:
        links.add(f'{skipped_lines_url}/{m[1]}/{m[2]}/a/80/8')
    if onclick:
      m = _TOGGLE_SECTION_RE.search(onclick)
      if m:
        links.add(f'/{m[1]}/patchset/{m[2]}')

  for el in html.find_all(['a', 'area', 'img', 'link', 'script']):
    attr = el.get('href') or el.get('src')
    if (attr.startswith(f'/{issue}/')
        or attr.startswith(f'https://{domain}/{issue}')):
      links.add(attr)

  return set(urllib.parse.urlparse(link).path for link in links)
