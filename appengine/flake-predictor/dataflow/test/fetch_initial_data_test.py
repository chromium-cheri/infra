# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


import unittest

from google.appengine.api import memcache
from google.appengine.ext import ndb
from google.appengine.ext import testbed

import apache_beam as beam
from apache_beam.testing import test_pipeline
from apache_beam.testing import util
from common.request_entity import Request, RequestManager
from dataflow import fetch_initial_data


class FetchInitialDataTest(unittest.TestCase):

  def setUp(self):
    super(FetchInitialDataTest, self).setUp()
    self.testbed = testbed.Testbed()
    self.testbed.activate()
    self.testbed.init_datastore_v3_stub()
    self.testbed.init_memcache_stub()
    # Clear ndb's in-context cache between tests.
    ndb.get_context().clear_cache()

  def tearDown(self):
    self.testbed.deactivate()
    super(FetchInitialDataTest, self).tearDown()

  def test_filter_bad_test_results(self):
    pipeline = test_pipeline.TestPipeline()
    result = (pipeline
              | beam.Create([{'test_result':[3, 7]}, {'test_result':[4, -1]}])
              | beam.ParDo(fetch_initial_data.FilterTestResults())
    )
    util.assert_that(result, util.is_empty())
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

  def test_entire_pipeline(self):
    pipeline = test_pipeline.TestPipeline()
    _ = (pipeline
         | beam.Create([{'master_name':'m1', 'builder_name':'b1',
                         'build_number':1, 'step_name':'s1',
                         'test_name':'t1', 'test_result':[3, 2]},
                        {'master_name':'m2', 'builder_name':'b2',
                         'build_number':2, 'step_name':'s2',
                         'test_name':'t2', 'test_result':[3, 2]},
                        {'master_name':'m3', 'builder_name':'b3',
                         'build_number':3, 'step_name':'s3',
                         'test_name':'t3', 'test_result':[3, 8]}])
         | beam.ParDo(fetch_initial_data.FilterTestResults())
         | beam.CombineGlobally(fetch_initial_data.GenerateNDBEntities())
    )
    pipeline.run()
    manager = RequestManager.load()
    temp1 = manager.pending[0].get()
    temp2 = manager.pending[1].get()
    e1 = temp1 if temp1.master_name == 'm1' else temp2
    e2 = temp2 if temp2.master_name == 'm2' else temp1
    self.assertEqual(len(manager.pending), 2)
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
