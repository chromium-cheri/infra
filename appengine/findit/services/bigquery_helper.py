# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Factilitates interacting with Bigquery through the REST API."""

import datetime
import httplib2
import json
import logging

from apiclient import discovery
from google.protobuf import json_format
from libs import time_util
from oauth2client import appengine as gae_oauth2client

# Bigquery authentication endpoint.
_AUTH_ENDPOINT = 'https://www.googleapis.com/auth/bigquery'

# Number of retries before giving up.
_REQUEST_RETRIES = 3

# Timeout for query requests.
_TIMEOUT_MS = 60000

# Caches the bigquery client. Dont't use this variable directly, call
# _GetBigqueryClient instead.
_BIGQUERY_CLIENT = None


def _GetBigqueryClient():
  """Returns a Bigquery api client for the current project."""
  global _BIGQUERY_CLIENT
  if _BIGQUERY_CLIENT is not None:
    return _BIGQUERY_CLIENT

  credentials = gae_oauth2client.AppAssertionCredentials(scope=_AUTH_ENDPOINT)
  http_auth = credentials.authorize(http=httplib2.Http(timeout=60))
  _BIGQUERY_CLIENT = discovery.build('bigquery', 'v2', http=http_auth)

  return _BIGQUERY_CLIENT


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

  def _TimestampTypeConversion(val, nullable=False):
    if nullable and val is None:
      return None
    return datetime.datetime.fromtimestamp(float(val))

  known_types = {
      'INTEGER': _IntegerTypeConversion,
      'STRING': _StringTypeConversion,
      'BOOLEAN': _BooleanTypeConversion,
      'TIMESTAMP': _TimestampTypeConversion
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


def ExecuteQuery(project_id, query, timeout=_TIMEOUT_MS):  # pragma: no cover
  return QueryRequest(_GetBigqueryClient(), project_id, query, timeout)


def QueryRequest(client, project_id, query, timeout):
  """Inserts the given rows into a bigquery table.

  Args:
    client (apiclient.dicovery): Bigquery client.
    project_id (str): Project Id in google cloud.
    query (str): query to run.
    timeout (int): timeout for query request.
  Returns:
    (boolean, [dict]) Boolean to indicate success/failure, and the rows that
        match the query.
  """
  body = {
      'kind': 'bigquery#queryRequest',
      'query': query,
      'timeoutMs': timeout,
      'useLegacySql': False,
      'parameterMode': 'NAMED',
      'queryParameters': []
  }
  request = client.jobs().query(projectId=project_id, body=body)
  #response = request.execute(num_retries=_REQUEST_RETRIES)

  #import json
  #print json.dumps(response)
  #return None, None

  tmp = '{"kind": "bigquery#queryResponse", "rows": [{"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1066576"}, {"v": "3"}, {"v": "3"}, {"v": "false"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560681}"}, {"v": ""}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.linux"}, {"v": "fuchsia_x64"}, {"v": "25366"}, {"v": "8945807154955447696"}, {"v": "mojo_unittests (with patch)"}, {"v": "MessageTest.SerializeSimpleMessageOneHandleWithContext"}, {"v": "1.527011495E9"}, {"v": [{"v": "CRASH"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1066091"}, {"v": "4"}, {"v": "4"}, {"v": "false"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560581}"}, {"v": ""}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.chromiumos"}, {"v": "linux-chromeos-rel"}, {"v": "7242"}, {"v": "8945817417349338160"}, {"v": "mash_browser_tests (with patch)"}, {"v": "WallpaperPolicyTest.SetResetClear"}, {"v": "1.527002444E9"}, {"v": [{"v": "TIMEOUT"}, {"v": "TIMEOUT"}, {"v": "TIMEOUT"}, {"v": "TIMEOUT"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1068298"}, {"v": "2"}, {"v": "2"}, {"v": "true"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560461}"}, {"v": ""}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.chromiumos"}, {"v": "linux-chromeos-rel"}, {"v": "6892"}, {"v": "8945864311640383152"}, {"v": "mash_browser_tests (with patch)"}, {"v": "FileManagerUITest.UI"}, {"v": "1.526958195E9"}, {"v": [{"v": "TIMEOUT"}, {"v": "TIMEOUT"}, {"v": "TIMEOUT"}, {"v": "TIMEOUT"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1055190"}, {"v": "1"}, {"v": "2"}, {"v": "true"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560414}"}, {"v": ""}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.mac"}, {"v": "mac_chromium_rel_ng"}, {"v": "51491"}, {"v": "8945873919576782480"}, {"v": "unit_tests (with patch)"}, {"v": "DownloadShelfControllerTest.AutoCloseAfterOpenWithMouseOffShelf"}, {"v": "1.526948896E9"}, {"v": [{"v": "CRASH"}, {"v": "CRASH"}, {"v": "CRASH"}, {"v": "CRASH"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1053159"}, {"v": "1"}, {"v": "5"}, {"v": "false"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560408}"}, {"v": ""}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.mac"}, {"v": "mac_chromium_rel_ng"}, {"v": "51476"}, {"v": "8945874687882832768"}, {"v": "browser_tests (with patch)"}, {"v": "HistoryApiTest.Delete"}, {"v": "1.526948322E9"}, {"v": [{"v": "TIMEOUT"}, {"v": "TIMEOUT"}, {"v": "TIMEOUT"}, {"v": "TIMEOUT"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1068929"}, {"v": "2"}, {"v": "3"}, {"v": "false"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560543}"}, {"v": ""}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.mac"}, {"v": "mac_chromium_rel_ng"}, {"v": "51906"}, {"v": "8945825326407003472"}, {"v": "browser_tests (with patch)"}, {"v": "MSE_ExternalClearKey/EncryptedMediaTest.Playback_VideoAudio_WebM/0"}, {"v": "1.526996665E9"}, {"v": [{"v": "TIMEOUT"}, {"v": "TIMEOUT"}, {"v": "TIMEOUT"}, {"v": "TIMEOUT"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1047268"}, {"v": "16"}, {"v": "16"}, {"v": "false"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560610}"}, {"v": ""}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.mac"}, {"v": "mac_chromium_rel_ng"}, {"v": "52076"}, {"v": "8945813662919970352"}, {"v": "browser_tests (with patch)"}, {"v": "MSE_ExternalClearKey/EncryptedMediaTest.PolicyCheck/0"}, {"v": "1.527006823E9"}, {"v": [{"v": "TIMEOUT"}, {"v": "TIMEOUT"}, {"v": "TIMEOUT"}, {"v": "TIMEOUT"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1064350"}, {"v": "5"}, {"v": "5"}, {"v": "true"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560518}"}, {"v": ""}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.mac"}, {"v": "mac_chromium_rel_ng"}, {"v": "51812"}, {"v": "8945839100767628128"}, {"v": "browser_tests (with patch)"}, {"v": "MSE_ExternalClearKey/EncryptedMediaTest.Playback_AudioClearVideo_WebM/0"}, {"v": "1.526981875E9"}, {"v": [{"v": "TIMEOUT"}, {"v": "TIMEOUT"}, {"v": "TIMEOUT"}, {"v": "TIMEOUT"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1053158"}, {"v": "8"}, {"v": "9"}, {"v": "true"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560408}"}, {"v": ""}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.mac"}, {"v": "mac_chromium_rel_ng"}, {"v": "51475"}, {"v": "8945874726489544624"}, {"v": "browser_tests (with patch)"}, {"v": "FileSystemApiTest.FileSystemApiOpenWritableExistingFileWithWriteTest"}, {"v": "1.52694929E9"}, {"v": [{"v": "TIMEOUT"}, {"v": "TIMEOUT"}, {"v": "TIMEOUT"}, {"v": "TIMEOUT"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1068947"}, {"v": "1"}, {"v": "3"}, {"v": "false"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560517}"}, {"v": ""}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.linux"}, {"v": "linux_chromium_rel_ng"}, {"v": "99129"}, {"v": "8945839414111057584"}, {"v": "interactive_ui_tests (with patch)"}, {"v": "WebViewFocusInteractiveTest.FocusAndVisibility"}, {"v": "1.526981937E9"}, {"v": [{"v": "FAIL"}, {"v": "FAIL"}, {"v": "FAIL"}, {"v": "FAIL"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1069247"}, {"v": "3"}, {"v": "3"}, {"v": "false"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560646}"}, {"v": ""}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.linux"}, {"v": "linux_chromium_rel_ng"}, {"v": "99446"}, {"v": "8945810384173667504"}, {"v": "not_site_per_process_interactive_ui_tests (with patch)"}, {"v": "WebViewFocusInteractiveTest.FocusAndVisibility"}, {"v": "1.527009797E9"}, {"v": [{"v": "FAIL"}, {"v": "FAIL"}, {"v": "FAIL"}, {"v": "FAIL"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1068212"}, {"v": "3"}, {"v": "3"}, {"v": "false"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560594}"}, {"v": "560594"}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.linux"}, {"v": "linux_chromium_rel_ng"}, {"v": "99344"}, {"v": "8945815531331629264"}, {"v": "site_per_process_webkit_layout_tests (with patch)"}, {"v": "synthetic_gestures/synthetic-pinch-zoom-gesture-touchscreen-zoom-in-slow-desktop.html"}, {"v": "1.527003733E9"}, {"v": [{"v": "TEXT"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1068198"}, {"v": "1"}, {"v": "2"}, {"v": "true"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560426}"}, {"v": "560426"}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.linux"}, {"v": "linux_chromium_rel_ng"}, {"v": "98833"}, {"v": "8945872845522629344"}, {"v": "webkit_layout_tests (with patch)"}, {"v": "http/tests/devtools/tracing/timeline-time/timeline-usertiming.js"}, {"v": "1.52694997E9"}, {"v": [{"v": "TEXT"}]}, {"v": [{"v": "SLOW"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1066252"}, {"v": "2"}, {"v": "2"}, {"v": "false"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560401}"}, {"v": "560401"}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.linux"}, {"v": "linux_chromium_rel_ng"}, {"v": "98782"}, {"v": "8945875834566543216"}, {"v": "site_per_process_webkit_layout_tests (with patch)"}, {"v": "synthetic_gestures/synthetic-pinch-zoom-gesture-touchscreen-zoom-in-slow-desktop.html"}, {"v": "1.526946358E9"}, {"v": [{"v": "TEXT"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1068636"}, {"v": "2"}, {"v": "2"}, {"v": "true"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560502}"}, {"v": "560502"}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.linux"}, {"v": "linux_chromium_rel_ng"}, {"v": "99057"}, {"v": "8945846957505043456"}, {"v": "site_per_process_webkit_layout_tests (with patch)"}, {"v": "synthetic_gestures/synthetic-pinch-zoom-gesture-touchscreen-zoom-in-slow-desktop.html"}, {"v": "1.526974509E9"}, {"v": [{"v": "TEXT"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1068265"}, {"v": "3"}, {"v": "3"}, {"v": "true"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560455}"}, {"v": "560455"}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.linux"}, {"v": "linux_chromium_rel_ng"}, {"v": "98922"}, {"v": "8945866124289005552"}, {"v": "site_per_process_webkit_layout_tests (with patch)"}, {"v": "synthetic_gestures/synthetic-pinch-zoom-gesture-touchscreen-zoom-in-slow-desktop.html"}, {"v": "1.52695576E9"}, {"v": [{"v": "TEXT"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1067558"}, {"v": "1"}, {"v": "1"}, {"v": "true"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560454}"}, {"v": ""}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.linux"}, {"v": "linux_chromium_rel_ng"}, {"v": "98921"}, {"v": "8945866262950440832"}, {"v": "not_site_per_process_browser_tests (with patch)"}, {"v": "LocalNTPJavascriptTest.SimpleJavascriptTests"}, {"v": "1.526956207E9"}, {"v": [{"v": "CRASH"}, {"v": "CRASH"}, {"v": "CRASH"}, {"v": "CRASH"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1066681"}, {"v": "4"}, {"v": "4"}, {"v": "true"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560458}"}, {"v": ""}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.linux"}, {"v": "linux_chromium_rel_ng"}, {"v": "98925"}, {"v": "8945865906574513056"}, {"v": "browser_tests (with patch)"}, {"v": "LocalNTPJavascriptTest.SimpleJavascriptTests"}, {"v": "1.526957007E9"}, {"v": [{"v": "CRASH"}, {"v": "CRASH"}, {"v": "CRASH"}, {"v": "CRASH"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1068218"}, {"v": "5"}, {"v": "5"}, {"v": "true"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560590}"}, {"v": "560590"}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.linux"}, {"v": "linux_chromium_rel_ng"}, {"v": "99332"}, {"v": "8945816329114487280"}, {"v": "webkit_layout_tests (with patch)"}, {"v": "paint/invalidation/filters/filter-repaint-accelerated-on-accelerated-filter.html"}, {"v": "1.527003316E9"}, {"v": [{"v": "TIMEOUT"}]}, {"v": [{"v": "SLOW"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1068218"}, {"v": "5"}, {"v": "5"}, {"v": "true"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560590}"}, {"v": "560590"}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.linux"}, {"v": "linux_chromium_rel_ng"}, {"v": "99332"}, {"v": "8945816329114487280"}, {"v": "webkit_layout_tests (with patch)"}, {"v": "virtual/outofblink-cors/external/wpt/service-workers/service-worker/registration-updateviacache.https.html"}, {"v": "1.527003316E9"}, {"v": [{"v": "TIMEOUT"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1066621"}, {"v": "1"}, {"v": "1"}, {"v": "true"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560608}"}, {"v": ""}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.linux"}, {"v": "linux_chromium_asan_rel_ng"}, {"v": "16977"}, {"v": "8945814030654528656"}, {"v": "base_unittests (with patch)"}, {"v": "TaskSchedulerWorkerTest.SchedulerWorkerObserver"}, {"v": "1.527004537E9"}, {"v": [{"v": "FAIL"}, {"v": "FAIL"}, {"v": "FAIL"}, {"v": "FAIL"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1066610"}, {"v": "4"}, {"v": "4"}, {"v": "true"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560433}"}, {"v": ""}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.linux"}, {"v": "linux_chromium_asan_rel_ng"}, {"v": "16515"}, {"v": "8945870690605660208"}, {"v": "base_unittests (with patch)"}, {"v": "TaskSchedulerWorkerTest.SchedulerWorkerObserver"}, {"v": "1.526952265E9"}, {"v": [{"v": "FAIL"}, {"v": "FAIL"}, {"v": "FAIL"}, {"v": "FAIL"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1066610"}, {"v": "4"}, {"v": "4"}, {"v": "true"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560401}"}, {"v": ""}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.linux"}, {"v": "linux_chromium_asan_rel_ng"}, {"v": "16448"}, {"v": "8945875531487614112"}, {"v": "content_browsertests (with patch)"}, {"v": "WebRtcDataBrowserTest.CallWithDataAndMedia"}, {"v": "1.52694914E9"}, {"v": [{"v": "FAIL"}, {"v": "FAIL"}, {"v": "FAIL"}, {"v": "FAIL"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1068551"}, {"v": "4"}, {"v": "4"}, {"v": "false"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560511}"}, {"v": ""}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.linux"}, {"v": "linux_chromium_tsan_rel_ng"}, {"v": "21062"}, {"v": "8945841802771826720"}, {"v": "services_unittests (with patch)"}, {"v": "FakeVideoCaptureDeviceDescriptorTest.CanUseSecondRequestedProxy"}, {"v": "1.526980074E9"}, {"v": [{"v": "FAIL"}, {"v": "FAIL"}, {"v": "FAIL"}, {"v": "FAIL"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1068249"}, {"v": "3"}, {"v": "3"}, {"v": "true"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560441}"}, {"v": ""}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.linux"}, {"v": "linux_chromium_tsan_rel_ng"}, {"v": "20863"}, {"v": "8945869145720167936"}, {"v": "cc_unittests (with patch)"}, {"v": "LayerTreeHostScrollbarsPixelTest.HugeTransformScale"}, {"v": "1.526952806E9"}, {"v": [{"v": "FAIL"}, {"v": "FAIL"}, {"v": "FAIL"}, {"v": "FAIL"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1067668"}, {"v": "1"}, {"v": "1"}, {"v": "true"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560549}"}, {"v": ""}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.linux"}, {"v": "linux_chromium_tsan_rel_ng"}, {"v": "21196"}, {"v": "8945823237091589168"}, {"v": "content_browsertests (with patch)"}, {"v": "SitePerProcessHitTestBrowserTest.OverlapSurfaceHitTestTest/2"}, {"v": "1.526998867E9"}, {"v": [{"v": "TIMEOUT"}, {"v": "TIMEOUT"}, {"v": "TIMEOUT"}, {"v": "TIMEOUT"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1068707"}, {"v": "2"}, {"v": "2"}, {"v": "true"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560507}"}, {"v": "560507"}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.android"}, {"v": "android-marshmallow-arm64-rel"}, {"v": "18"}, {"v": "8945844234843886784"}, {"v": "webgl_conformance_tests on Android device Nexus 5X (with patch)"}, {"v": "gpu_tests.webgl_conformance_integration_test.WebGLConformanceIntegrationTest.WebglConformance_conformance_glsl_constructors_glsl_construct_mat3"}, {"v": "1.526979168E9"}, {"v": [{"v": "FAIL"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1065827"}, {"v": "3"}, {"v": "5"}, {"v": "true"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560537}"}, {"v": "560537"}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.android"}, {"v": "android-marshmallow-arm64-rel"}, {"v": "36"}, {"v": "8945828673491969504"}, {"v": "webgl_conformance_tests on Android device Nexus 5X (with patch)"}, {"v": "gpu_tests.webgl_conformance_integration_test.WebGLConformanceIntegrationTest.WebglConformance_conformance_glsl_constructors_glsl_construct_mat3"}, {"v": "1.526993325E9"}, {"v": [{"v": "FAIL"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1068646"}, {"v": "1"}, {"v": "2"}, {"v": "false"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560509}"}, {"v": "560509"}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.android"}, {"v": "android-marshmallow-arm64-rel"}, {"v": "22"}, {"v": "8945842949001089712"}, {"v": "webgl_conformance_tests on Android device Nexus 5X (with patch)"}, {"v": "gpu_tests.webgl_conformance_integration_test.WebGLConformanceIntegrationTest.WebglConformance_conformance_glsl_bugs_qualcomm_crash"}, {"v": "1.526980638E9"}, {"v": [{"v": "FAIL"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1058710"}, {"v": "5"}, {"v": "6"}, {"v": "false"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560515}"}, {"v": "560515"}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.android"}, {"v": "android-marshmallow-arm64-rel"}, {"v": "23"}, {"v": "8945840386685260944"}, {"v": "webgl_conformance_tests on Android device Nexus 5X (with patch)"}, {"v": "gpu_tests.webgl_conformance_integration_test.WebGLConformanceIntegrationTest.WebglConformance_conformance_glsl_bugs_sketchfab_lighting_shader_crash"}, {"v": "1.526983958E9"}, {"v": [{"v": "FAIL"}]}, {"v": [{"v": "PASS"}]}]}, {"f": [{"v": "chromium/chromium/src"}, {"v": "chromium-review.googlesource.com"}, {"v": ""}, {"v": "1066065"}, {"v": "3"}, {"v": "3"}, {"v": "false"}, {"v": "https://chromium.googlesource.com/chromium/src"}, {"v": "refs/heads/master@{#560560}"}, {"v": "560560"}, {"v": "chromium"}, {"v": "try"}, {"v": "tryserver.chromium.android"}, {"v": "android-marshmallow-arm64-rel"}, {"v": "42"}, {"v": "8945820034135771280"}, {"v": "webgl_conformance_tests on Android device Nexus 5X (with patch)"}, {"v": "gpu_tests.webgl_conformance_integration_test.WebGLConformanceIntegrationTest.WebglConformance_conformance_glsl_bugs_qualcomm_crash"}, {"v": "1.527002606E9"}, {"v": [{"v": "FAIL"}]}, {"v": [{"v": "PASS"}]}]}], "jobReference": {"projectId": "findit-for-me-staging", "location": "US", "jobId": "job_12o8F-mYEmeOt3dZURSvUi1nevkT"}, "jobComplete": true, "totalRows": "31", "totalBytesProcessed": "163025222930", "cacheHit": false, "schema": {"fields": [{"type": "STRING", "name": "cq_name", "mode": "NULLABLE"}, {"type": "STRING", "name": "gerrit_host", "mode": "NULLABLE"}, {"type": "STRING", "name": "gerrit_project", "mode": "NULLABLE"}, {"type": "INTEGER", "name": "change_id", "mode": "NULLABLE"}, {"type": "STRING", "name": "patchset_group_id", "mode": "NULLABLE"}, {"type": "INTEGER", "name": "patchset_id", "mode": "NULLABLE"}, {"type": "BOOLEAN", "name": "committed", "mode": "NULLABLE"}, {"type": "STRING", "name": "gitiles_repository", "mode": "NULLABLE"}, {"type": "STRING", "name": "gitiles_revision_cp", "mode": "NULLABLE"}, {"type": "STRING", "name": "chromium_revision", "mode": "NULLABLE"}, {"type": "STRING", "name": "luci_project", "mode": "NULLABLE"}, {"type": "STRING", "name": "buildbucket", "mode": "NULLABLE"}, {"type": "STRING", "name": "master_name", "mode": "NULLABLE"}, {"type": "STRING", "name": "builder", "mode": "NULLABLE"}, {"type": "INTEGER", "name": "build_number", "mode": "NULLABLE"}, {"type": "INTEGER", "name": "build_id", "mode": "NULLABLE"}, {"type": "STRING", "name": "step_name", "mode": "NULLABLE"}, {"type": "STRING", "name": "test_name", "mode": "NULLABLE"}, {"type": "TIMESTAMP", "name": "test_start_msec", "mode": "NULLABLE"}, {"type": "STRING", "name": "test_actual", "mode": "REPEATED"}, {"type": "STRING", "name": "test_expected", "mode": "REPEATED"}]}}'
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

  return InsertRequest(_GetBigqueryClient(), project_id, dataset_id, table_id,
                       rows)
