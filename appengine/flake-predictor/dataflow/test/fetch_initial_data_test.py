# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


import apache_beam as beam
import unittest

from apache_beam.testing import test_pipeline
from apache_beam.testing import util
from google.appengine.api import memcache
from google.appengine.ext import ndb
from google.appengine.ext import testbed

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
         | beam.ParDo(fetch_initial_data.GenerateNDBEntities())
    )
    pipeline.run()
    manager = RequestManager.load()
    self.assertEqual(len(manager.pending), 1)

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
         | beam.ParDo(fetch_initial_data.GenerateNDBEntities())
    )
    pipeline.run()
    manager = RequestManager.load()
    self.assertEqual(len(manager.pending), 2)
