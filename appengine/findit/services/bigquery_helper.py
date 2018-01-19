# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Factilitates interacting with Bigquery."""
import httplib2
import json

from apiclient import discovery
from google.protobuf import json_format
from oauth2client import appengine as gae_oauth2client

_PROJECT_ID = 'findit-for-me'
_BIGQUERY_AUTH_ENDPOINT = 'https://www.googleapis.com/auth/bigquery'


def _CreateBigqueryClient():
  """Returns a Bigquery api client for the current project."""
  credentials = gae_oauth2client.AppAssertionCredentials(
      scope=_BIGQUERY_AUTH_ENDPOINT)
  http = credentials.authorize(http=httplib2.Http(timeout=60))
  return discovery.build('bigquery', 'v2', http=http)


def _BigqueryInsertRequest(client, datasetId, tableId, rows):
  """Inserts the given rows into a bigquery table.

  Args:
    (apiclient.dicovery) client: Bigquery client.
    (str) datasetId: Dataset Id in Bigquery.
    (str) stableId: Table Id in Bigquery.
    ([dict]) rows: Messages to send.
  Returns:
    (dict) Server response with possible errors {'insertErrors': <errors>}
  """
  body = {
    'kind': 'bigquery#tableDataInsertAllRequest',
    'rows': rows,
  }
  return client.tabledata().insertAll(projectId=_PROJECT_ID,
                                      datasetId=datasetId,
                                      tableId=tableId,
                                      body=body).execute()


def ReportEventsToBigquery(events, datasetId, tableId):
  """Report the given events to the dataset/table."""
  bigquery_client = _CreateBigqueryClient()
  rows = [
    {
      'json': json.loads(json_format.MessageToJson(event,
                          preserving_proto_field_name=True))
    } for event in events
  ]


  response = _BigqueryInsertRequest(bigquery_client, datasetId, tableId, rows)
  return response.get('insertErrors')