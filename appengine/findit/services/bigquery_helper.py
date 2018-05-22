# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Factilitates interacting with Bigquery through the REST API."""

import httplib2
import json
import logging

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


def _SchemaResponseToDicts(schema):
  """Interprets a schema response into a usable python dictionary.

  Args:
      schema (dict): Type and name of the row fields. Example:
          [
            { 'type': 'INTEGER', 'name': 'field_name'},
            ...
          ]
  Returns:
    ([dict]) schema with fields and type conversion function attached. Example:
        {
          'name': 'example_field',
          'type_conversion_function': <function>,
          'nullable': True/False
        }
  """

  def _IntegerTypeConversion(val, nullable=False):
    if nullable and val is None:
      return None
    return int(val)

  def _StringTypeConversion(val, nullable=False):
    if nullable and val is None:
      return None
    return str(val)

  def _BooleanTypeConversion(val, nullable=False):
    if nullable and val is None:
      return None
    return val.lower() == 'true'

  known_types = {
      'INTEGER': _IntegerTypeConversion,
      'STRING': _StringTypeConversion,
      'BOOLEAN': _BooleanTypeConversion
  }

  schema_dicts = []
  for schema_field in schema:
    schema_dicts.append({
        'name':
            schema_field['name'],
        'type_conversion_function':
            known_types.get(schema_field['type'], lambda x, y: x),
        'nullable':
            schema_field['mode'] == 'NULLABLE'
    })
  return schema_dicts


def _AssignTypeToRow(schema, row):
  """Uses a map to parse a given row's field, and assign it to obj.

  Args:
    schema (dict): Type and name of the row fields. Example:
        [
          { 'type': 'INTEGER', 'name': 'field_name'},
          ...
        ]
    row (dict): Raw row from bigquery response.
        {'f': [
            {'v': '8955294276910866544'},
            {'v': 'false'},
            {'v': 'tryserver.chromium.mac'}
        ]}
  Returns:
    (dict) Row in the form of a typed python dict.
  """
  row_dict = {}
  for idx, schema_field in enumerate(schema):
    type_func = schema_field['type_conversion_function']
    row_dict[schema_field['name']] = type_func(row['f'][idx]['v'],
                                               schema_field['nullable'])
  return row_dict


def _RowsResponseToDicts(schema, rows):
  """Parses the raw rows coming from bigquery to a list of dicts.

  Args:
    schema ([dict]): The schema interpereted by _SchemaResponseToDict.
        [{
          'name': 'example_field',
          'type_conversion_function': <function>,
          'nullable': True/False
        }, ...]
    rows ([dict]): Rows from the bigquery database.
        [{ 'f': [{'v': '8955294276910866544'},
                 {'v': 'false'},
                 {'v': 'tryserver.chromium.mac'}
                ], ...
        }]
  Returns:
    ([dict]) Parsed rows from input.
  """
  schema = _SchemaResponseToDicts(schema)

  parsed_rows = []
  for row in rows:
    parsed_rows.append(_AssignTypeToRow(schema, row))

  return parsed_rows


def InsertRequest(client, project_id, dataset_id, table_id, rows):
  """Inserts the given rows into a bigquery table.

  Args:
    client (apiclient.dicovery): Bigquery client.
    project_id (str): Project Id in google cloud.
    dataset_id (str): Dataset Id in Bigquery.
    table_id (str): Table Id in Bigquery.
    rows ([dict]): Messages to send.
  Returns:
    (boolean) True if success, false otherwise.
  """
  body = {
      'kind': 'bigquery#tableDataInsertAllRequest',
      'rows': rows,
  }
  request = client.tabledata().insertAll(
      projectId=project_id, datasetId=dataset_id, tableId=table_id, body=body)
  response = request.execute(num_retries=_REQUEST_RETRIES)
  if response.get('insertErrors'):
    logging.error('InsertRequest reported errors: %r',
                  response.get('insertErrors'))
    return False

  return True


def ExecuteQuery(project_id, query):  # pragma: no cover
  return QueryRequest(_CreateBigqueryClient(), project_id, query)


def QueryRequest(client,
                 project_id,
                 query,
                 timeout=_TIMEOUT_MS,
                 use_legacy_sql=_USE_LEGACY_SQL):
  """Inserts the given rows into a bigquery table.

  Args:
    client (apiclient.dicovery): Bigquery client.
    project_id (str): Project Id in google cloud.
    dataset_id (str): Dataset Id in Bigquery.
    table_id (str): Table Id in Bigquery.
    query (str): query to run.
  Returns:
    (boolean, [dict]) Boolean to indicate success/failure, and the rows that
        match the query.
  """
  #query = "SELECT * FROM `chrome-infra-events.aggregated.cq_attempts` LIMIT 1"

  """query = query + " LIMIT 10"

  body = {
      'kind': 'bigquery#queryRequest',
      'query': query,
      'timeoutMs': timeout,
      'useLegacySql': use_legacy_sql,
      'parameterMode': 'NAMED',
      'queryParameters': []
  }
  request = client.jobs().query(projectId=project_id, body=body)
  response = request.execute(num_retries=_REQUEST_RETRIES)"""

  #import json
  #print json.dumps(response)

  tmp = '{"kind": "bigquery#queryResponse", "rows": [{"f": [{"v": "1063317"}, {"v": "2"}, {"v": "false"}, {"v": "chromium/chromium/src"}, {"v": "chromium"}, {"v": "try"}, {"v": "linux-chromeos-rel"}, {"v": "8946314564165951248"}, {"v": "tryserver.chromium.chromiumos"}, {"v": "linux-chromeos-rel"}, {"v": "3890"}, {"v": "sync_integration_tests (with patch)"}, {"v": "SingleClientUserEventsSyncTest.PreserveConsentsOnDisableSync"}, {"v": "2018-05-17 03:59:06 UTC"}, {"v": "CQ_FALSE_REJECTION"}]}, {"f": [{"v": "1063315"}, {"v": "3"}, {"v": "false"}, {"v": "chromium/chromium/src"}, {"v": "chromium"}, {"v": "try"}, {"v": "linux-chromeos-rel"}, {"v": "8946314220783022944"}, {"v": "tryserver.chromium.chromiumos"}, {"v": "linux-chromeos-rel"}, {"v": "3892"}, {"v": "interactive_ui_tests (with patch)"}, {"v": "All/AutofillInteractiveIsolationTest.DeletingFrameUnderSuggestion/1"}, {"v": "2018-05-17 03:57:46 UTC"}, {"v": "CQ_FALSE_REJECTION"}]}, {"f": [{"v": "1054525"}, {"v": "7"}, {"v": "false"}, {"v": "chromium/chromium/src"}, {"v": "chromium"}, {"v": "try"}, {"v": "mac_chromium_rel_ng"}, {"v": "8946146052711915376"}, {"v": "tryserver.chromium.mac"}, {"v": "mac_chromium_rel_ng"}, {"v": "50511"}, {"v": "browser_tests (with patch)"}, {"v": "HistoryApiTest.GetVisits"}, {"v": "2018-05-19 00:24:51 UTC"}, {"v": "CQ_FALSE_REJECTION"}]}, {"f": [{"v": "1064593"}, {"v": "1"}, {"v": "true"}, {"v": "chromium/chromium/src"}, {"v": "chromium"}, {"v": "try"}, {"v": "mac_chromium_rel_ng"}, {"v": "8946263526364319456"}, {"v": "tryserver.chromium.mac"}, {"v": "mac_chromium_rel_ng"}, {"v": "49016"}, {"v": "net_unittests (with patch)"}, {"v": "URLRequestTestFTP.RawBodyBytes"}, {"v": "2018-05-17 17:49:37 UTC"}, {"v": "CQ_FALSE_REJECTION"}]}, {"f": [{"v": "1063997"}, {"v": "1"}, {"v": "true"}, {"v": "chromium/chromium/src"}, {"v": "chromium"}, {"v": "try"}, {"v": "mac_chromium_rel_ng"}, {"v": "8946273945284928320"}, {"v": "tryserver.chromium.mac"}, {"v": "mac_chromium_rel_ng"}, {"v": "48863"}, {"v": "net_unittests (with patch)"}, {"v": "SSLClientSocketReadTest.Read_WithFatalAlert/0"}, {"v": "2018-05-17 15:04:33 UTC"}, {"v": "CQ_FALSE_REJECTION"}]}, {"f": [{"v": "1063997"}, {"v": "1"}, {"v": "true"}, {"v": "chromium/chromium/src"}, {"v": "chromium"}, {"v": "try"}, {"v": "mac_chromium_rel_ng"}, {"v": "8946273945284928320"}, {"v": "tryserver.chromium.mac"}, {"v": "mac_chromium_rel_ng"}, {"v": "48863"}, {"v": "net_unittests (with patch)"}, {"v": "OCSPVerify/HTTPSOCSPVerifyTest.VerifyResult/23"}, {"v": "2018-05-17 15:04:33 UTC"}, {"v": "CQ_FALSE_REJECTION"}]}, {"f": [{"v": "1063997"}, {"v": "1"}, {"v": "true"}, {"v": "chromium/chromium/src"}, {"v": "chromium"}, {"v": "try"}, {"v": "mac_chromium_rel_ng"}, {"v": "8946273945284928320"}, {"v": "tryserver.chromium.mac"}, {"v": "mac_chromium_rel_ng"}, {"v": "48863"}, {"v": "net_unittests (with patch)"}, {"v": "SSLClientSocketReadTest.Read_Interrupted/0"}, {"v": "2018-05-17 15:04:33 UTC"}, {"v": "CQ_FALSE_REJECTION"}]}, {"f": [{"v": "1063997"}, {"v": "1"}, {"v": "true"}, {"v": "chromium/chromium/src"}, {"v": "chromium"}, {"v": "try"}, {"v": "mac_chromium_rel_ng"}, {"v": "8946273945284928320"}, {"v": "tryserver.chromium.mac"}, {"v": "mac_chromium_rel_ng"}, {"v": "48863"}, {"v": "net_unittests (with patch)"}, {"v": "OCSPVerify/HTTPSOCSPVerifyTest.VerifyResult/2"}, {"v": "2018-05-17 15:04:33 UTC"}, {"v": "CQ_FALSE_REJECTION"}]}, {"f": [{"v": "1063997"}, {"v": "1"}, {"v": "true"}, {"v": "chromium/chromium/src"}, {"v": "chromium"}, {"v": "try"}, {"v": "mac_chromium_rel_ng"}, {"v": "8946273945284928320"}, {"v": "tryserver.chromium.mac"}, {"v": "mac_chromium_rel_ng"}, {"v": "48863"}, {"v": "net_unittests (with patch)"}, {"v": "SSLClientSocketReadTest.Read_WithAsyncZeroReturn/1"}, {"v": "2018-05-17 15:04:33 UTC"}, {"v": "CQ_FALSE_REJECTION"}]}, {"f": [{"v": "1056389"}, {"v": "3"}, {"v": "true"}, {"v": "chromium/chromium/src"}, {"v": "chromium"}, {"v": "try"}, {"v": "linux_chromium_rel_ng"}, {"v": "8946314828515190784"}, {"v": "tryserver.chromium.linux"}, {"v": "linux_chromium_rel_ng"}, {"v": "95764"}, {"v": "not_site_per_process_sync_integration_tests (with patch)"}, {"v": "SingleClientUserEventsSyncTest.PreserveConsentsOnDisableSync"}, {"v": "2018-05-17 04:04:57 UTC"}, {"v": "CQ_FALSE_REJECTION"}]}], "jobReference": {"projectId": "findit-for-me-staging", "location": "US", "jobId": "job_ZvxdTNgDNGVrlTJtzfTmzo-b1PCW"}, "jobComplete": true, "totalRows": "10", "totalBytesProcessed": "952895294926", "cacheHit": false, "schema": {"fields": [{"type": "STRING", "name": "issue", "mode": "NULLABLE"}, {"type": "STRING", "name": "patchset", "mode": "NULLABLE"}, {"type": "BOOLEAN", "name": "committed", "mode": "NULLABLE"}, {"type": "STRING", "name": "cq_name", "mode": "NULLABLE"}, {"type": "STRING", "name": "luci_project", "mode": "NULLABLE"}, {"type": "STRING", "name": "bucket", "mode": "NULLABLE"}, {"type": "STRING", "name": "builder", "mode": "NULLABLE"}, {"type": "INTEGER", "name": "build_id", "mode": "NULLABLE"}, {"type": "STRING", "name": "master_name", "mode": "NULLABLE"}, {"type": "STRING", "name": "builder_name", "mode": "NULLABLE"}, {"type": "INTEGER", "name": "build_number", "mode": "NULLABLE"}, {"type": "STRING", "name": "step_name", "mode": "NULLABLE"}, {"type": "STRING", "name": "test_name", "mode": "NULLABLE"}, {"type": "STRING", "name": "attempt_ts", "mode": "NULLABLE"}, {"type": "STRING", "name": "flake_type", "mode": "NULLABLE"}]}}'
  import json
  response = json.loads(tmp)

  if response.get('errors'):
    logging.error('QueryRequest reported errors: %s', response.get('errors'))
    return False, []

  if response.get('totalRows') == '0':
    logging.info('QueryRequest succeeded, but there were no rows returned.')
    return True, []

  if (not response.get('jobComplete') or not response.get('schema') or
      not response.get('rows')):
    logging.error('QueryRequest succeeded, but there were missing fields.')
    return False, []

  return True, _RowsResponseToDicts(response['schema']['fields'],
                                    response['rows'])


def ReportEventsToBigquery(events_and_ids, project_id, dataset_id, table_id):
  """Reports the given events to the dataset/table.

  Args:
    events_and_ids ([(protobuf, str)]): List of tuples containing the events to
        be inserted and the insert ids associated with that insert.
    project_id (str): Project Id in google cloud.
    dataset_id (str): Dataset Id in Bigquery.
    table_id (str): Table Id in Bigquery.

  Returns:
    (boolean) True if success, false otherwise.
  """
  rows = [{
      'json':
          json.loads(
              json_format.MessageToJson(
                  event,
                  preserving_proto_field_name=True,
                  including_default_value_fields=True)),
      'insertId':
          insert_id
  } for event, insert_id in events_and_ids]

  return InsertRequest(_CreateBigqueryClient(), project_id, dataset_id,
                       table_id, rows)
