"""Gerrit functions for rollbacking changes to interact with Gerrit REST API."""

import json

# from components import utils
from analysis import net
from google.appengine.ext import ndb
from six.moves import urllib


AUTH_SCOPE = 'https://www.googleapis.com/auth/gerritcodereview'
RESPONSE_PREFIX = ")]}'"


@ndb.tasklet
def fetch_data_async(
    hostname, path, payload=None, headers=None, **kwargs
):
  """Sends request to Gerrit, returns parsed data or raw response.

  See 'net.request_async' for list of accepted kwargs.

  Args:
    hostname: Gerrit hostname.
    path: Request path.
    payload: Optional payload for the request (for POST, PUT, etc.).
    headers: Optional headers for the request.

  Returns:
    Deserialized response body on success.
    None on 404 response.

  Raises:
    net.Error on communication errors or unexpected response format.
  """
  assert not path.startswith('/'), path
  assert 'scopes' not in kwargs, kwargs['scopes']

  try:
    url = urllib.parse.urljoin('https://' + hostname, 'a/' + path)
    _headers = (headers or {}).copy()

    _headers['Accept'] = 'application/json'
    if payload:
      _headers['Content-Type'] = 'application/json; charset=utf-8'
    _payload = json.dumps(payload, sort_keys=True, default=str) if payload else None

    result = yield net.request_async(
        url, scopes=[AUTH_SCOPE], payload=_payload, headers=_headers, **kwargs
    )

    if result is None:
      raise ndb.Return(None)
    if not result.startswith(RESPONSE_PREFIX):
      msg = 'Unexpected response format. Expected prefix %s. Received: %s' % (
          RESPONSE_PREFIX,
          result,
      )
      raise net.Error(msg, status_code=200, response=result)
    raise ndb.Return(json.loads(result[len(RESPONSE_PREFIX) :]))

  except net.NotFoundError:
    raise ndb.Return(None)


def rollback_change(
    hostname, change_id
):
  """Gets the rollback change of a given change.

  Args:
    hostname (str): Gerrit hostname.
    change_id: Gerrit change id, such as project~branch~I1234567890.

  Returns:
    The json response of the rollback change.
  """
  path = '/changes/%s/revert' % (change_id)
  return fetch_data_async(hostname, path).get_result()
