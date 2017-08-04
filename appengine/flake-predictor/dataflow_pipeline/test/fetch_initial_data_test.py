# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


from mock import patch
import unittest

import apache_beam as beam
from apache_beam.testing import test_pipeline
from apache_beam.testing import util
from dataflow.common import chops_beam
from google.appengine.ext import ndb

from common.request_entity import Request, RequestManager
from dataflow_pipeline import fetch_initial_data
import main
from testing_utils import testing


class FetchInitialDataTest(testing.AppengineTestCase):
  app_module = main.app

  def setUp(self):
    super(FetchInitialDataTest, self).setUp()
    ndb.get_context().clear_cache()

  def tearDown(self):
    super(FetchInitialDataTest, self).tearDown()

  def test_filter_bad_test_results(self):
    pipeline = test_pipeline.TestPipeline()
    result = (pipeline
              | beam.Create([{'test_result':[3, 2]}, {'test_result':[4, -1]}])
              | beam.ParDo(fetch_initial_data.FilterTestResults())
    )
    util.assert_that(result, util.equal_to([{'test_result':[3, 2]}]))
    pipeline.run()

  def test_generate_ndb_entities(self):
    pipeline = test_pipeline.TestPipeline()
    _ = (pipeline
         | beam.Create([{'master_name':'test_master',
                         'builder_name':'test_builder',
                         'build_number':1234, 'step_name':'test_step',
                         'test_name':'test', 'test_result':[3, 2]}])
         | beam.CombineGlobally(fetch_initial_data.GenerateNDBEntities())
    )
    pipeline.run()
    manager = RequestManager.load()
    entity = manager.pending[0].get()
    self.assertEqual(len(manager.pending), 1)
    self.assertEqual(entity.master_name, 'test_master')
    self.assertEqual(entity.builder_name, 'test_builder')
    self.assertEqual(entity.build_number, 1234)
    self.assertEqual(entity.step_name, 'test_step')
    self.assertEqual(entity.test_name, 'test')
    self.assertEqual(entity.test_results, [3, 2])

  # TODO(kdillon): Find out why this test is failing. It seems that the
  # transforms in the pipeline are not always executed to completion. The
  # request returns successfully but there is nothing stored in the manager.
  # The pipeline stops at different points depending on the run.
  @unittest.skip("Does not run entire pipeline")
  @patch.object(chops_beam, 'BQRead')
  def test_entire_pipeline(self, mock_bq_read):
    query = [{'master_name':'m1', 'builder_name':'b1',
              'build_number':1, 'step_name':'s1',
              'test_name':'t1', 'test_result':[3, 2]},
             {'master_name':'m2', 'builder_name':'b2',
              'build_number':2, 'step_name':'s2',
              'test_name':'t2', 'test_result':[3, 2]},
             {'master_name':'m3', 'builder_name':'b3',
              'build_number':3, 'step_name':'s3',
              'test_name':'t3', 'test_result':[3, 8]}]
    mock_bq_read.return_value = beam.Create(query)

    response = self.test_app.get('/cron/trigger-pipeline')
    self.assertEqual(response.status_int, 200)

    manager = RequestManager.load()
    self.assertEqual(len(manager.pending), 2)
    e1, e2 = sorted(manager.pending, key=lambda p: p.master_name)
    self.assertEqual(e1.master_name, 'm1')
    self.assertEqual(e1.builder_name, 'b1')
    self.assertEqual(e1.build_number, 1)
    self.assertEqual(e1.step_name, 's1')
    self.assertEqual(e1.test_name, 't1')
    self.assertEqual(e1.test_results, [3, 2])
    self.assertEqual(e2.master_name, 'm2')
    self.assertEqual(e2.builder_name, 'b2')
    self.assertEqual(e2.build_number, 2)
    self.assertEqual(e2.step_name, 's2')
    self.assertEqual(e2.test_name, 't2')
    self.assertEqual(e2.test_results, [3, 2])
