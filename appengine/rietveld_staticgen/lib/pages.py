# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import requests

from google.cloud import storage


_HOST = 'https://codereview.chromium.org/'
_BUCKET_NAME = 'chromium-review-lemur-test'

_ISSUE = 'Issue'
_PATCH_SET = 'PatchSet'
_PATCH = 'Patch'
_KNOWN_TYPES = (_ISSUE, _PATCH_SET, PATCH)


session = requests.Session()
client = storage.Client()


class FatalError(Exception):
  """Fatal failure to process a Rietveld page.

  The task to process the rietveld page failed with a fatal error and shouldn't
  be retried.
  """
  pass


def process_page(path, page_type, private):
  """Fetch, process and upload Rietveld pages.

  Fetch pages from an existing Rietveld instance, process it to remove dynamic
  content, and upload the resulting page to Google Storage.

  Args:
    path: The page to fetch, e.g. '/1234/patchset/5'
    page_type: One of 'Issue', 'PatchSet' or 'Patch'.
    private: Whether this page is from a private Rietveld issue.
  """
  if page_type not in _KNOWN_PAGE_TYPES:
    raise FatalError(
        f'Expected page type to be one of {_KNOWN_PAGE_TYPES}, got {page_type}')

  response = session.get(
      posixpath.join(_HOST, path), headers=_get_auth_headers())

  # Forward transient errors to the client so tasks can be retried.
  if response.status_code >= 500 or response.status_code == 429:
    response.raise_for_status()

  # TODO(crbug.com/1146637): Process page content to remove dynamic links and
  # unarchived pages.
  content = response.text

  # Add a '/index.html' for issue pages. This makes it more convenient to browse
  # issues on Google Storage.
  if page_type == _ISSUE:
    if not path.endswith('/'):
      path += '/'
    path += 'index.html'

  # Upload processed page to Google Storage
  bucket = client.get_bucket(_BUCKET_NAME)
  blob = bucket.blob(path)
  blob.upload_from_string(content)
  blob.metadata = {
    'Rietveld-Private': private,
    'Status-Code': response.status_code,
  }
  blob.content_type = response.headers['content-type']
  blob.patch()


def _get_auth_headers():
  # Fetch access token from metadata server.
  # https://cloud.google.com/run/docs/securing/service-identity#access_tokens
  TOKEN_URL = ('http://metadata.google.internal/computeMetadata/v1'
               '/instance/service-accounts/default/token')
  TOKEN_HEADERS = {'Metadata-Flavor': 'Google'}

  response = session.get(TOKEN_URL, headers=TOKEN_HEADERS)
  response.raise_for_status()

  # Extract the access token from the response.
  access_token = response.json()['access_token']

  return {'Authorization': f'Bearer {access_token}'}
