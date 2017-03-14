# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

# TODO: In the new layout, this should move to the ./services or
# ./services/waterfall_app directories, since it is only used by Waterfall.

# TODO: we ought to abstract over the HTTP_CLIENT member (which is only
# used by the Post method) by passing it to the constructor. That way
# things are more losely coupled, improving modularity and reducing
# fragility. In addition, for easier mocking, we may want to just have
# the thing passed for HTTP_CLIENT to be ``callable``, rather than giving
# a name to the method we use on that object.

import json
import logging
import re
import urlparse

from infra_api_clients.codereview import codereview
from infra_api_clients.codereview import cl_info
from gae_libs.http.http_client_appengine import HttpClientAppengine


_RIETVELD_ISSUE_NUMBER_RE = re.compile('^/(\d+)/?.*')


class Rietveld(codereview.CodeReview):
  """The implementation of CodeReview interface for Rietveld."""
  HTTP_CLIENT = HttpClientAppengine(follow_redirects=False)

  def _GetXsrfToken(self, rietveld_url):
    """Returns the xsrf token for follow-up requests."""
    headers = {
        'X-Requesting-XSRF-Token': '1',
        'Accept': 'text/plain',
    }
    url = '%s/xsrf_token' % rietveld_url
    status_code, xsrf_token = self.HTTP_CLIENT.Post(
        url, data=None, headers=headers)
    if status_code != 200:
      logging.error('Failed to get xsrf token from %s', rietveld_url)
      xsrf_token = None
    return xsrf_token

  def _GetRietveldUrlAndIssueNumber(self, issue_url):
    """Parses the given Rietveld issue url.

    Args:
      issue_url(str): The url to an issue on Rietveld.
    Returns:
      (rietveld_url, issue_number)
      rietveld_url(str): The root url of the Rietveld app.
      issue_number(str): The issue number.
    """
    u = urlparse.urlparse(issue_url)
    rietveld_url = 'https://%s' % u.netloc  # Enforces https.
    issue_number = _RIETVELD_ISSUE_NUMBER_RE.match(u.path).group(1)
    return rietveld_url, issue_number

  def _EncodeMultipartFormData(self, fields):
    """Encodes form fields for multipart/form-data"""
    BOUNDARY = '-F-I-N-D-I-T-M-E-S-S-A-G-E-'
    CRLF = '\r\n'
    lines = []
    for key, value in fields.iteritems():
      lines.append('--' + BOUNDARY)
      lines.append('Content-Disposition: form-data; name="%s"' % key)
      lines.append('')
      lines.append(str(value))
    lines.append('--' + BOUNDARY + '--')
    lines.append('')
    body = CRLF.join(lines)
    content_type = 'multipart/form-data; boundary=%s' % BOUNDARY
    return content_type, body

  def _ParseClInfo(self, data, cl):
    patchset_to_revision_regex = re.compile(
      r'Committed patchset #\d+ \(id:(?P<patchid>\d+)\) as '
      r'https://.*(?P<revision>[a-f\d]{40})')
    def patchset_to_revision_func(cl, message):
      matches = patchset_to_revision_regex.match(message['text'])
      patchset_id = matches.group('patchid')
      revision = matches.group('revision')
      timestamp = message['date']
      commit = cl_info.Commit(patchset_id, revision, timestamp)
      cl.commits.append(commit)

    patchset_reverted_to_issue_regex = re.compile(
      r'A revert of this CL \(patchset #\d+ id:(?P<patchid>\d+)\) has been '
      r'created in (?P<issueurl>.*) by (?P<reverter>.*)'
      r'.\n\nThe reason for reverting is: (?P<reason>.*)')
    def patchset_reverted_to_issue_func(cl, message):
      matches = patchset_reverted_to_issue_regex.match(message['text'])
      patchset_id = matches.group('patchid')
      issue_url = matches.group('issueurl')
      reverter = matches.group('reverter')
      timestamp = message['date']
      revert_cl = self.GetClDetails(issue_url)
      revert = cl_info.Revert(patchset_id, revert_cl, reverter, timestamp)
      cl.reverts.append(revert)

    message_regexes_and_funcs = [
      [patchset_to_revision_regex, patchset_to_revision_func],
      [patchset_reverted_to_issue_regex, patchset_reverted_to_issue_func]]

    # Assume these come sorted by date
    for message in data['messages']:
      for regex, details_func in message_regexes_and_funcs:
        if regex.match(message['text']):
          details_func(cl, message)
    cl.closed = data['closed']
    return cl

  def GetClDetails(self, issue_url):
    rietveld_url, issue_number = self._GetRietveldUrlAndIssueNumber(issue_url)
    url = '%s/api/%s?messages=true' % (rietveld_url, issue_number)
    status_code, content = self.HTTP_CLIENT.Get(url)
    if status_code == 200:  # pragma: no branch
      return self._ParseClInfo(json.loads(content), cl_info.ClInfo(issue_url))
    return None  # pragma: no cover

  def PostMessage(self, issue_url, message):
    rietveld_url, issue_number = self._GetRietveldUrlAndIssueNumber(issue_url)
    url = '%s/%s/publish' % (rietveld_url, issue_number)
    xsrf_token = self._GetXsrfToken(rietveld_url)
    if not xsrf_token:
      return False
    form_fields = {
        'xsrf_token': xsrf_token,
        'message': message,
        'message_only': 'True',
        'add_as_reviewer': 'False',
        'send_mail': 'True',
        'no_redirect': 'True',
    }
    content_type, body = self._EncodeMultipartFormData(form_fields)
    headers = {
        'Content-Type': content_type,
        'Accept': 'text/plain',
    }
    status_code, content = self.HTTP_CLIENT.Post(
        url, data=body, headers=headers)
    return status_code == 200 and content == 'OK'
