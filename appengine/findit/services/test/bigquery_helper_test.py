# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import mock
import unittest

from apiclient import discovery
from oauth2client import appengine as gae_oauth2client

from model.proto.gen.compile_analysis_pb2 import CompileAnalysisCompletionEvent
from services import bigquery_helper

class BigqueryHelperTest(unittest.TestCase):

  @mock.patch.object(gae_oauth2client, 'AppAssertionCredentials')
  @mock.patch.object(discovery, 'build')
  def testCreateBigqueryClient(self, mock_client, mock_gae_oauth):
    mock_gae_oauth.return_value = mock.Mock()
    mock_gae_oauth.return_value.authorize = mock.Mock()
    bigquery_helper._CreateBigqueryClient()

    self.assertTrue(mock_client.called)
    self.assertTrue(mock_gae_oauth.called)
    self.assertTrue(mock_gae_oauth.return_value.authorize.called)

  def testBigqueryInsertRequest(self):
    mock_client = mock.Mock()
    mock_client.tabledata().insertAll().execute.return_value = {}
    bigquery_helper._BigqueryInsertRequest(mock_client, 'project',
                                           'dataset', 'table', [])
    self.assertTrue(mock_client.tabledata().insertAll().execute.called)

  @mock.patch.object(bigquery_helper, '_BigqueryInsertRequest', return_value={})
  @mock.patch.object(bigquery_helper, '_CreateBigqueryClient')
  def testReportEventsToBigQuery(self, *_):
    event = CompileAnalysisCompletionEvent()

    self.assertEqual(None,
                     bigquery_helper.ReportEventsToBigquery([event],
                                                            ['insertid'],
                                                            'projectid',
                                                            'datasetid',
                                                            'tableid'))

  @mock.patch.object(bigquery_helper,
                     '_BigqueryInsertRequest',
                     return_value={'insertErrors': 'error'})
  @mock.patch.object(bigquery_helper, '_CreateBigqueryClient')
  def testReportEventsToBigQueryWithError(self, *_):
    event = CompileAnalysisCompletionEvent()
    self.assertEqual('error',
                     bigquery_helper.ReportEventsToBigquery([event],
                                                            ['insertid'],
                                                            'projectid',
                                                            'datasetid',
                                                            'tableid'))