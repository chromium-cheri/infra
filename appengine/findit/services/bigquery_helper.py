# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Factilitates interacting with Bigquery."""
import httplib2
import json

from apiclient import discovery
from google.protobuf import json_format
from oauth2client import appengine as gae_oauth2client

_BIGQUERY_AUTH_ENDPOINT = 'https://www.googleapis.com/auth/bigquery'
_CREDENTIALS = gae_oauth2client.AppAssertionCredentials(
    scope=_BIGQUERY_AUTH_ENDPOINT)
_CLIENT = discovery.build(
    'bigquery',
    'v2',
    http=_CREDENTIALS.authorize(http=httplib2.Http(timeout=60)))
_REQUEST_RETRIES = 10


def _CreateBigqueryClient():
  """Returns a Bigquery api client for the current project."""
  return _CLIENT


def _BigqueryInsertRequest(client, projectId, datasetId, tableId, rows):
  """Inserts the given rows into a bigquery table.

  Args:
    (apiclient.dicovery) client: Bigquery client.
    (str) projectId: Project Id in google cloud.
    (str) datasetId: Dataset Id in Bigquery.
    (str) tableId: Table Id in Bigquery.
    ([dict]) rows: Messages to send.
  Returns:
    (dict) Server response with possible errors {'insertErrors': <errors>}
  """
  body = {
    'kind': 'bigquery#tableDataInsertAllRequest',
    'rows': rows,
  }
  request = client.tabledata().insertAll(projectId=projectId,
                                         datasetId=datasetId,
                                         tableId=tableId,
                                         body=body)
  return request.execute(num_retries=_REQUEST_RETRIES)


def ReportEventsToBigquery(events, insert_ids, projectId, datasetId, tableId):
  """Report the given events to the dataset/table.

  Args:
    (protobuf) events: List of events to report.
    ([str]) insert_ids: List of ids unique to each event.
    (str) projectId: Project Id in google cloud.
    (str) datasetId: Dataset Id in Bigquery.
    (str) tableId: Table Id in Bigquery.

  Returns:
    ([str]): List of errors or None.
  """
  bigquery_client = _CreateBigqueryClient()
  rows = [
    {
      'json': json.loads(json_format.MessageToJson(event,
                          preserving_proto_field_name=True))
    } for event in events
  ]

  for index, insert_id in enumerate(insert_ids):
    rows[index]['insertId'] = insert_id

  response = _BigqueryInsertRequest(bigquery_client, projectId,
                                    datasetId, tableId, rows)
  return response.get('insertErrors')