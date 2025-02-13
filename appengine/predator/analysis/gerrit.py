"""Gerrit functions for rollbacking changes to interact with Gerrit REST API."""

import json
import logging

from analysis import net
from google.appengine.ext import ndb
from six.moves import urllib


AUTH_SCOPE = 'https://www.googleapis.com/auth/gerritcodereview'
RESPONSE_PREFIX = ")]}'"


@ndb.tasklet
def fetch_data_async(hostname, path, payload=None, headers=None, **kwargs):
  """Sends request to Gerrit, returns parsed data dict.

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
    _payload = (
        json.dumps(payload, sort_keys=True, default=str) if payload else None
    )

    result = yield net.request_async(
        url, scopes=[AUTH_SCOPE], payload=_payload, headers=_headers, **kwargs
    )

    if not result:
      logging.info('No result for %s from the Gerrit API', url)
      raise ndb.Return(None)
    if not result.startswith(RESPONSE_PREFIX):
      msg = 'Unexpected response format. Expected prefix %s. Received: %s' % (
          RESPONSE_PREFIX,
          result,
      )
      logging.warning(msg)
      raise net.Error(msg, status_code=200, response=result)
    raise ndb.Return(json.loads(result[len(RESPONSE_PREFIX) :]))

  except net.NotFoundError:
    raise ndb.Return(None)


def rollback_change(hostname, change_id):
  """Gets the rollback CL of a given change.

  Args:
    hostname: Gerrit hostname.
    change_id: Gerrit change id, such as project~branch~I1234567890.

  Returns:
    The json response of the rollback change.
  """
  path = 'changes/%s/revert' % (change_id)
  return fetch_data_async(hostname, path, method='POST').get_result()

def get_changes(hostname, change_id):
  path = 'changes/%s' % (change_id)
  return fetch_data_async(hostname, path, method='GET').get_result()

def trigger_cq_dryrun(
    hostname,
    change_id,
    revision,
    message=None,
    labels=None,
    notify=None):
  """Seting a review with the label {"Commit-Queue": +1} can trigger CQ Dryrun.

  Args:
    hostname (str): Gerrit hostname.
    change_id: Gerrit change id, such as project~branch~I1234567890.
    revision: a commit sha for the patchset to review.
    message: text message.
    labels: a dict of label names and their values, such as {'Verified': 1}.
    notify: who to notify. Supported values:
      None - use default behavior, same as 'ALL'.
      'NONE': do not notify anyone.
      'OWNER': notify owner of the change_id.
      'OWNER_REVIEWERS': notify owner and OWNER_REVIEWERS.
      'ALL': notify anyone interested in the Change.
  """
  if not notify:
    notify = str(notify).upper()
  assert notify in (None, 'NONE', 'OWNER', 'OWNER_REVIEWERS', 'ALL')
  body = {
      'labels': labels,
      'message': message,
      'notify': notify,
  }
  body = {k:v for k, v in body.items() if v}
  path = 'changes/%s/revisions/%s/review' % (change_id, revision)
  return fetch_data_async(hostname, path, method='POST', payload=body).get_result()
