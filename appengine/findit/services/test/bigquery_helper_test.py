# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import json
import mock
import unittest

from apiclient import discovery
from oauth2client import appengine as gae_oauth2client
from google.protobuf import json_format

from services import bigquery_helper


class BigqueryHelperTest(unittest.TestCase):

  @mock.patch.object(discovery, 'build')
  def testCreateBigqueryClient(self, mock_client):
    bigquery_helper._CreateBigqueryClient()

    self.assertTrue(mock_client.called)

  def testAssignTypeFromSchema(self):
    schema_field = {'type': 'INTEGER', 'name': 'field_name', 'mode': 'NULLABLE'}
    row = {'f': [{'v': '123'}, {'v': 'false'}, {'v': 'tryserver.chromium.mac'}]}

    obj = {}
    bigquery_helper._AssignTypeFromSchema(0, schema_field, row, obj)
    self.assertEqual(obj, {'field_name': 123})

  def testAssignTypeFromSchemaWithNullable(self):
    schema_field = {'type': 'INTEGER', 'name': 'field_name', 'mode': 'NULLABLE'}
    row = {'f': [{'v': None}]}

    obj = {}
    bigquery_helper._AssignTypeFromSchema(0, schema_field, row, obj)
    self.assertEqual(obj, {'field_name': None})

    schema_field = {'type': 'BOOLEAN', 'name': 'field_name', 'mode': 'NULLABLE'}

    obj = {}
    bigquery_helper._AssignTypeFromSchema(0, schema_field, row, obj)
    self.assertEqual(obj, {'field_name': None})

    schema_field = {'type': 'STRING', 'name': 'field_name', 'mode': 'NULLABLE'}

    obj = {}
    bigquery_helper._AssignTypeFromSchema(0, schema_field, row, obj)
    self.assertEqual(obj, {'field_name': None})

  def testAssignTypeFromSchemaWithUnknownSchema(self):
    schema_field = {'type': 'FOOBAR', 'name': 'field_name', 'mode': 'NULLABLE'}
    row = {'f': [{'v': '123'}, {'v': 'false'}, {'v': 'tryserver.chromium.mac'}]}

    obj = {}
    bigquery_helper._AssignTypeFromSchema(0, schema_field, row, obj)
    self.assertEqual(obj, {'field_name': '123'})

  def testRowsResponseToDicts(self):
    schema = [{
        'type': 'FOOBAR',
        'name': 'f1',
        'mode': 'NULLABLE'
    }, {
        'type': 'INTEGER',
        'name': 'f2',
        'mode': 'NULLABLE'
    }, {
        'type': 'STRING',
        'name': 'f3',
        'mode': 'NULLABLE'
    }, {
        'type': 'BOOLEAN',
        'name': 'f4',
        'mode': 'NULLABLE'
    }]

    rows = [
        {
            'f': [{
                'v': '123'
            }, {
                'v': '100'
            }, {
                'v': 'tryserver.chromium.mac'
            }, {
                'v': 'false'
            }]
        },
        {
            'f': [{
                'v': '321'
            }, {
                'v': '200'
            }, {
                'v': 'fryserver.chromium.mac'
            }, {
                'v': 'true'
            }]
        },
    ]

    result_rows = bigquery_helper._RowsResponseToDicts(schema, rows)
    self.assertEqual(result_rows, [{
        'f1': '123',
        'f2': 100,
        'f3': 'tryserver.chromium.mac',
        'f4': False
    }, {
        'f1': '321',
        'f2': 200,
        'f3': 'fryserver.chromium.mac',
        'f4': True
    }])

  def testBigqueryInsertRequest(self):
    mock_client = mock.Mock()
    mock_client.tabledata().insertAll().execute.return_value = {}
    bigquery_helper.InsertRequest(mock_client, 'project', 'dataset', 'table',
                                  [])
    self.assertTrue(mock_client.tabledata().insertAll().execute.called)

  @mock.patch.object(
      bigquery_helper, '_RowsResponseToDicts', return_value=[{
          'foo': 1
      }])
  def testBigqueryQueryRequest(self, _):
    mock_client = mock.Mock()
    mock_client.jobs().query().execute.return_value = {
        "totalRows": 1,
        "jobComplete": True,
        "schema": {"fields": 'mock_fields'},
        "rows": ["rows"]
    }
    success, rows = bigquery_helper.QueryRequest(mock_client, 'project',
                                                 'query')
    self.assertTrue(mock_client.jobs().query().execute.called)
    self.assertTrue(success)
    self.assertEqual(len(rows), 1)

  def testBigqueryQueryRequestNoRows(self):
    mock_client = mock.Mock()
    mock_client.jobs().query().execute.return_value = {'totalRows': '0'}
    success, rows = bigquery_helper.QueryRequest(mock_client, 'project',
                                                 'query')
    self.assertTrue(mock_client.jobs().query().execute.called)
    self.assertTrue(success)
    self.assertEqual(rows, [])

  def testBigqueryQueryRequestWithErrors(self):
    mock_client = mock.Mock()
    mock_client.jobs().query().execute.return_value = {'errors': ['error']}
    success, rows = bigquery_helper.QueryRequest(mock_client, 'project',
                                                 'query')
    self.assertTrue(mock_client.jobs().query().execute.called)
    self.assertFalse(success)
    self.assertEqual(rows, [])

  def testBigqueryQueryRequestWithMissingFields(self):
    mock_client = mock.Mock()
    mock_client.jobs().query().execute.return_value = {}
    success, rows = bigquery_helper.QueryRequest(mock_client, 'project',
                                                 'query')
    self.assertTrue(mock_client.jobs().query().execute.called)
    self.assertFalse(success)
    self.assertEqual(rows, [])

  @mock.patch.object(bigquery_helper, '_CreateBigqueryClient')
  @mock.patch.object(json_format, 'MessageToJson')
  @mock.patch.object(bigquery_helper, 'InsertRequest', return_value={})
  def testReportEventsToBigQuery(self, insert_fn, json_func, *_):
    request_dict = {"hello": "world"}
    json_func.return_value = json.dumps(request_dict)

    events_and_ids = [(None, 'insertid')]
    self.assertEqual(None,
                     bigquery_helper.ReportEventsToBigquery(
                         events_and_ids, 'projectid', 'datasetid', 'tableid'))
    args, _ = insert_fn.call_args
    self.assertEqual(args[-1], [{'json': request_dict, 'insertId': 'insertid'}])

  @mock.patch.object(bigquery_helper, '_CreateBigqueryClient')
  @mock.patch.object(json_format, 'MessageToJson')
  @mock.patch.object(
      bigquery_helper,
      'InsertRequest',
      return_value={
          'insertErrors': ['error']
      })
  def testReportEventsToBigQueryWithError(self, insert_fn, json_func, *_):
    request_dict = {"hello": "world"}
    json_func.return_value = json.dumps(request_dict)

    events_and_ids = [(None, 'insertid')]
    self.assertEqual(['error'],
                     bigquery_helper.ReportEventsToBigquery(
                         events_and_ids, 'projectid', 'datasetid', 'tableid'))
    args, _ = insert_fn.call_args
    self.assertEqual(args[-1], [{'json': request_dict, 'insertId': 'insertid'}])
