# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Factilitates interacting with Bigquery through the REST API."""

import httplib2
import json

from apiclient import discovery
from google.protobuf import json_format
from oauth2client import appengine as gae_oauth2client

# Client constants.
_BIGQUERY_AUTH_ENDPOINT = 'https://www.googleapis.com/auth/bigquery'
_CREDENTIALS = gae_oauth2client.AppAssertionCredentials(
    scope=_BIGQUERY_AUTH_ENDPOINT)
_HTTP_AUTH = _CREDENTIALS.authorize(http=httplib2.Http(timeout=60))
_REQUEST_RETRIES = 3

# Query Constants.
# Timeout for query requests, 60 seconds.
_TIMEOUT_MS = 60000
# Use standard SQL for queries.
_USE_LEGACY_SQL = False


# TODO (crbug.com/807501): Cache the client.
def _CreateBigqueryClient():
  """Returns a Bigquery api client for the current project.

  Logic is encapsulated for testing purposes.
  """
  client = discovery.build('bigquery', 'v2', http=_HTTP_AUTH)
  return client


def _AssignTypeFromSchema(idx, schema_field, row, obj):
  """Uses a map to parse a given row's field, and assign it to obj.

  Args:
    (int) idx: The offset into the row where the field to be parsed is.
    (dict) schema_field: Type and name of the given field. Example:
        { 'type': 'INTEGER', 'name': 'field_name'}
    (dict) row: Raw row from bigquery response. Example:
        'f': [
            {'v': '8955294276910866544'},
            {'v': 'false'},
            {'v': 'tryserver.chromium.mac'}
        ],
    (dict) obj: Dictionary to write the field into.
  """
  known_types = {
      'INTEGER': int,
      'STRING': str,
      'BOOLEAN': lambda x: x.lower() == 'true'
  }
  # print schema_field
  type_func = known_types.get(schema_field['type'])
  if type_func:  # Convert if we know the type.
    obj[schema_field['name']] = type_func(row['f'][idx]['v'])
  else:  # No type will be kept as a string.
    obj[schema_field['name']] = row['f'][idx]['v']


def _RowsResponseToDicts(schema, rows):
  """Parses the raw rows coming from bigquery to a list of dicts.

  Args:
    (dict) schema: The schema with required fields type, name. Example:
        [{ 'type': 'INTEGER', 'name': 'field_name'}
         { 'type'}: 'STRING, 'name': 'another_field_name'},
         ...]
    ([dict]) rows: Rows from the bigquery database. Example:
        [{ 'f': [{'v': '8955294276910866544'},
                 {'v': 'false'},
                 {'v': 'tryserver.chromium.mac'}
                ], ...
        }]
  Returns:
    ([dict]) Parsed rows from input.
  """
  parsed_rows = []
  for row in rows:
    obj = {}
    for idx, schema_field in enumerate(schema):
      _AssignTypeFromSchema(idx, schema_field, row, obj)
    parsed_rows.append(obj)
  return parsed_rows


def InsertRequest(client, project_id, dataset_id, table_id, rows):
  """Inserts the given rows into a bigquery table.

  Args:
    (apiclient.dicovery) client: Bigquery client.
    (str) project_id: Project Id in google cloud.
    (str) dataset_id: Dataset Id in Bigquery.
    (str) table_id: Table Id in Bigquery.
    ([dict]) rows: Messages to send.
  Returns:
    (dict) Server response with possible errors {'insertErrors': <errors>}
  """
  body = {
      'kind': 'bigquery#tableDataInsertAllRequest',
      'rows': rows,
  }
  request = client.tabledata().insertAll(
      projectId=project_id, datasetId=dataset_id, tableId=table_id, body=body)
  return request.execute(num_retries=_REQUEST_RETRIES)


def QueryRequest(client,
                 project_id,
                 query,
                 timeout=_TIMEOUT_MS,
                 use_legacy_sql=_USE_LEGACY_SQL):
  """Inserts the given rows into a bigquery table.

  Args:
    (apiclient.dicovery) client: Bigquery client.
    (str) project_id: Project Id in google cloud.
    (str) dataset_id: Dataset Id in Bigquery.
    (str) table_id: Table Id in Bigquery.
    (str): query: query to run.
  Returns:
    ([dict]) rows that match the query.
  """
  body = {
      'kind': 'bigquery#queryRequest',
      'query': query,
      'timeoutMs': timeout,
      'useLegacySql': use_legacy_sql,
      'parameterMode': "NAMED",
      'queryParameters': []
  }
  request = client.jobs().query(projectId=project_id, body=body)
  response = request.execute(num_retries=_REQUEST_RETRIES)
  print response
  if response.get('errors'):
    return response.get('errors')

  if (not response.get('jobComplete') or not response['jobComplete'] or
      not response.get('schema') or not response.get('rows')):
    return ['Some required fields are missing.']

  return _RowsResponseToDicts(response['schema']['fields'], response['rows'])


def ReportEventsToBigquery(events_and_ids, project_id, dataset_id, table_id):
  """Reports the given events to the dataset/table.

  Args:
    ([(protobuf, str)]) events_and_ids: List of tuples containing the events to
        be inserted and the insert ids associated with that insert.
    (str) project_id: Project Id in google cloud.
    (str) dataset_id: Dataset Id in Bigquery.
    (str) table_id: Table Id in Bigquery.

  Returns:
    ([str]): List of errors or None.
  """
  rows = [{
      'json':
          json.loads(
              json_format.MessageToJson(
                  event, preserving_proto_field_name=True)),
      'insertId':
          insert_id
  } for event, insert_id in events_and_ids]

  response = InsertRequest(_CreateBigqueryClient(), project_id, dataset_id,
                           table_id, rows)
  return response.get('insertErrors')
