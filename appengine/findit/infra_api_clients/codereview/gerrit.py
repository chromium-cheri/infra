# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json
import logging
from urlparse import urlparse

from infra_api_clients.codereview import codereview
from gae_libs.http.http_client_appengine import HttpClientAppengine


class Gerrit(codereview.CodeReview):  # pragma: no cover
  """Stub for implementing Gerrit support."""
  HTTP_CLIENT = HttpClientAppengine(follow_redirects=False)

  def _Get(self, *parts):
    """Makes a simple get to Gerrit's API and parses the json output."""
    # Prepend /a/ to make the request authenticated
    parts = ['a'] + list(parts)
    url = 'https://%s/%s' % (self._server_hostname, '/'.join(parts))
    # This header tells gerrit to send compact (non-pretty) JSON which is
    # more efficient and encouraged for automated tools.
    headers = {'Accept': 'application/json'}
    status_code, content = self.HTTP_CLIENT.Get(url, headers=headers)
    if status_code != 200:
      logging.error('Call to Gerrit returned %d error code for %s. Response %s'
                    % (status_code, url, content))
      return None
    # Remove XSSI magic prefix
    if content.startswith(')]}\''):
      content = content[4:]
    return json.loads(content)

  def GetCodeReviewUrl(self, change_id):
    return 'https://%s/q/%s' % (self._server_hostname, change_id)

  def GetChangeIdForReview(self, review_url):
    # We support /q/ and /c/ formats
    parsed_url = urlparse(review_url)
    if parsed_url.path.startswith('/q/'):
      return parsed_url.path.split('/')[2]
    else:
      # Assume the url looks like https://gerrit_host/c/12345 where 12345 is
      # a numerical legacy change number.
      legacy_change_number = parsed_url.path.split('/')[2]
      change_info = self._Get('changes', legacy_change_number)
      if change_info:
        return change_info['change_id']
    logging.error('Could not resolve %s to a Gerrit change id', review_url)
    return None

  # TODO(crbug.com/702681): flesh out these methods
  def PostMessage(self, change_id, message):
    raise NotImplementedError()

  def CreateRevert(self, reason, change_id, patchset_id=None):
    raise NotImplementedError()

  def AddReviewers(self, change_id, reviewers, message=None):
    raise NotImplementedError()

  def GetClDetails(self, change_id):
    raise NotImplementedError()
