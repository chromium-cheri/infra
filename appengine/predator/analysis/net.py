# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

# This file is a simplified version of `luci/appengine/components/components/net.py`
# with Python 3 compatible.

import logging
import os

from google.appengine.api import app_identity
from google.appengine.api import urlfetch
from google.appengine.ext import ndb
from google.appengine.runtime import apiproxy_errors
from six.moves import urllib

EMAIL_SCOPE = 'https://www.googleapis.com/auth/userinfo.email'


class Error(Exception):
  """Raised on non-transient errors.

  Attribute response is response body.
  """

  def __init__(self, msg, status_code, response, headers=None):
    super(Error, self).__init__(msg)
    self.status_code = status_code
    self.headers = headers or {}
    self.response = response


class NotFoundError(Error):
  """Raised if endpoint returns 404."""


class AuthError(Error):
  """Raised if endpoint returns 401 or 403."""


class MethodNotAllowed(Error):
  """Raised if endpoint returns 405."""


# Do not log Error exception raised from a tasklet, it is expected to happen.
ndb.add_flow_exception(Error)

def _error_class_for_status(status_code):
  if status_code == 404:
    return NotFoundError
  if status_code in (401, 403):
    return AuthError
  if status_code == 405:
    return MethodNotAllowed
  return Error

def urlfetch_async(**kwargs):
  """To be mocked in tests."""
  return ndb.get_context().urlfetch(**kwargs)

@ndb.tasklet
def request_async(
    url,
    method='GET',
    payload=None,
    headers=None,
    scopes=None,
    deadline=None,
):
  """Sends a REST API request, returns raw unparsed response.

  Retries the request on transient errors for up to |max_attempts| times.

  Args:
    url: url to send the request to.
    method: HTTP method to use, e.g. GET, POST, PUT.
    payload: raw data to put in the request body.
    headers: additional request headers.
    scopes: OAuth2 scopes for the access token (ok skip auth if None).
    deadline: deadline for a single attempt (10 sec by default).
    max_attempts: how many times to retry on errors (4 times by default).
    response_headers: a dict to populate with the response headers.
    expected_codes: a set of HTTP status codes to consider successful in
      addition to the default set.

  Returns:
    Buffer with raw response.

  Raises:
    NotFoundError on 404 response.
    AuthError on 401 or 403 response.
    Error on any other non-transient error.
  """
  deadline = 10 if deadline is None else deadline
  headers = (headers or {}).copy()
  # 901 CLIENT STATUS_ERROR. See gae_ts_mon/common/http_metrics.py
  default_status_code = 901
  tok, _ = app_identity.get_access_token(scopes)
  if tok:
    headers['Authorization'] = 'Bearer ' + tok
  if payload is not None:
    assert isinstance(payload, str), type(payload)
    assert method in ('CREATE', 'POST', 'PUT'), method

  logging.info('%s %s', method, url)
  try:
    response = yield urlfetch_async(
        url=url,
        payload=payload,
        method=method,
        headers=headers,
        follow_redirects=False,
        deadline=deadline,
        validate_certificate=True,
    )
    default_status_code = response.status_code if response else default_status_code
  except Exception as e:
    # Transient network error or URL fetch service RPC deadline.
    logging.warning('%s %s failed: %s', method, url, e)
    raise _error_class_for_status(default_status_code)(
        'Failed to call %s' % url,
        default_status_code,
        response.content if response else None,
        headers=response.headers if response else None)
  raise ndb.Return(response.content)

