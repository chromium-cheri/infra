# Copyright (c) 2019 The LUCI Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Token Server Client."""

import json

from infra_libs import httplib2_utils
from infra_internal.services.cq import constants
from infra_internal.services.cq import errors


class TokenMintError(Exception):
  def __init__(self, response=None, exc_obj=None):
    super(TokenMintError, self).__init__()
    self.response = response
    self.exc_obj = exc_obj


class ProjectNotFoundError(TokenMintError):
  pass


class TokenServerClient(object):

  def __init__(self, token_server_hostname, credentials):
    self._token_server_hostname = token_server_hostname
    self._transport = _get_transport(credentials)
    self._error_manager = errors.ErrorManager('token_server')

  def get_project_token(self, project):
    """Gets a project token from LUCI token server.

    Args:
      project (string): Defines the project for which
        a token is obtained for.

    Returns:
      (token, expiry) tuple

    Raises:
      ProjectNotFoundError: If 'project' doesn't exist or doesn't have
        configured project-scoped service account.
      TokenMintError: For all other errors.
    """
    with self._error_manager.capture_exceptions() as error_ctx:
      response, content = self._transport.request(
        uri='https://%s/prpc/%s/%s'%(
          self._token_server_hostname,
          'tokenserver.minter.TokenMinter"',
          'MintProjectToken'
        ),
        method='POST',
        body=json.dumps({
          'luci_project': project,
          'oauth_scope':[
            'https://www.googleapis.com/auth/cloud-platform'],
          'min_validity_duration':1800,
        }),
        headers={
          'Content-Type': 'application/json',
          'Accept': 'application/json',
          'X-Prpc-Timeout': '%dS' %
            constants.DEFAULT_SOCKET_TIMEOUT.total_seconds(),
        })
    if error_ctx.error:
      raise TokenMintError(response=None, exc_obj=error_ctx.error)
    if response.status == 404:
      raise ProjectNotFoundError(response)
    if response.status != 200:
      raise TokenMintError(response)
    resp = json.loads(self._remove_xssi_header(content.decode()))
    return resp['accessToken'], resp['expiry']

  _XSSI_HDR = ")]}\'\n"

  def _remove_xssi_header(self, s):
    return s.lstrip(self._XSSI_HDR)


def _get_transport(creds_file):
  return httplib2_utils.get_authenticated_http(
      credentials_filename=creds_file,
      timeout=constants.DEFAULT_SOCKET_TIMEOUT.total_seconds())
