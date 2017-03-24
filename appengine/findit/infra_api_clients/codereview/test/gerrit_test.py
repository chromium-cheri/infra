# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json
import mock

from testing_utils import testing

from infra_api_clients.codereview.gerrit import Gerrit
from libs.http import retry_http_client


CHANGE_ID = 'I9f5b1c5a20f8a632308feaee49ccbd3877573269'

GET_CHANGE_RESPONSE = """)]}'
{
  "id": "infra%2Finfra~master~I9f5b1c5a20f8a632308feaee49ccbd3877573269",
  "project": "infra/infra",
  "branch": "master",
  "hashtags": [],
  "change_id": "I9f5b1c5a20f8a632308feaee49ccbd3877573269",
  "subject": "[Findit] Adding stub for implementing Gerrit (codereview subclass).",
  "status": "MERGED",
  "created": "2017-03-20 23:51:51.000000000",
  "updated": "2017-03-23 22:50:43.000000000",
  "submitted": "2017-03-23 22:50:43.000000000",
  "insertions": 175,
  "deletions": 43,
  "unresolved_comment_count": 7,
  "_number": 457290,
  "owner": {
    "_account_id": 1118104
  }
}
"""


class DummyHttpClient(retry_http_client.RetryHttpClient):

  def __init__(self):
    super(DummyHttpClient, self).__init__()
    self.responses = {}
    self.requests = []

  def SetResponse(self, url, result):
    self.responses[url] = result

  def GetBackoff(self, *_):  # pragma: no cover
    """Override to avoid sleep."""
    return 0

  def _Get(self, url, _, headers):
    self.requests.append((url, None, headers))
    return self.responses.get(url, (404, 'Not Found'))

  def _Post(self, url, data, _, headers):  # pragma: no cover
    self.requests.append((url, data, headers))
    return self.responses.get(url, (404, 'Not Found'))

  def _Put(self, *_):  # pragma: no cover
    pass


class GerritTest(testing.AppengineTestCase):

  def setUp(self):
    super(GerritTest, self).setUp()
    self.http_client = DummyHttpClient()
    self.server_hostname = 'server.host.name'
    self.gerrit = Gerrit(self.server_hostname)
    self.gerrit.HTTP_CLIENT = self.http_client

  def testGetChangeIdForChangeNumberUrl(self):
    self.http_client.SetResponse(
        'https://server.host.name/a/changes/457290',
        (200, GET_CHANGE_RESPONSE))
    change_id = self.gerrit.GetChangeIdForReview(
        'https://server.host.name/c/457290/')
    self.assertEqual(CHANGE_ID, change_id)

  def testGetChangeIdForChangeIdUrl(self):
    change_id = self.gerrit.GetChangeIdForReview('https://server.host.name/q/'
                                                 + CHANGE_ID)
    self.assertFalse(self.http_client.requests)
    self.assertEqual(CHANGE_ID, change_id)

  def testGetChangeIdForBadUrl(self):
    change_id = self.gerrit.GetChangeIdForReview('https://bad.host/c/457290/')
    self.assertIsNone(change_id)
