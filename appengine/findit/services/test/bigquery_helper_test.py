# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import json
import mock
import unittest

from apiclient import discovery
from oauth2client import appengine as gae_oauth2client
from google.protobuf import json_format

from model.proto.gen.compile_analysis_pb2 import CompileAnalysisCompletionEvent
from services import bigquery_helper

class BigqueryHelperTest(unittest.TestCase):

  @mock.patch.object(discovery, 'build')
  def testCreateBigqueryClient(self, mock_client):
    bigquery_helper._CreateBigqueryClient()

    self.assertTrue(mock_client.called)

  def testBigqueryInsertRequest(self):
    mock_client = mock.Mock()
    mock_client.tabledata().insertAll().execute.return_value = {}
    bigquery_helper._InsertRequest(mock_client, 'project',
                                           'dataset', 'table', [])
    self.assertTrue(mock_client.tabledata().insertAll().execute.called)

  @mock.patch.object(bigquery_helper, '_InsertRequest', return_value={})
  @mock.patch.object(bigquery_helper, '_CreateBigqueryClient')
  def testReportEventsToBigQuery(self, _, insert_fn):
    event = CompileAnalysisCompletionEvent()

    events_and_ids = [(event, 'insertid')]
    self.assertEqual(None,
                     bigquery_helper.ReportEventsToBigquery(events_and_ids,
                                                            'projectid',
                                                            'datasetid',
                                                            'tableid'))
    args, _ = insert_fn.call_args
    print args
    self.assertEqual(args[-1], [{
      'json': json.loads(json_format.MessageToJson(event,
                          preserving_proto_field_name=True)),
      'insertId': 'insertid'
    }])

  @mock.patch.object(bigquery_helper,
                     '_InsertRequest',
                     return_value={'insertErrors': ['error']})
  @mock.patch.object(bigquery_helper, '_CreateBigqueryClient')
  def testReportEventsToBigQueryWithError(self, *_):
    event = CompileAnalysisCompletionEvent()
    events_and_ids = [(event, 'insertid')]
    self.assertEqual(['error'],
                     bigquery_helper.ReportEventsToBigquery(events_and_ids,
                                                            'projectid',
                                                            'datasetid',
                                                            'tableid'))