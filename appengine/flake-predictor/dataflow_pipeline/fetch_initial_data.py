# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


import logging
import os
import sys
import webapp2

sys.path.insert(0, os.path.join(
  os.path.dirname(os.path.dirname(__file__)), 'third_party'))

from aenum import Enum
import apache_beam as beam
from dataflow.common import chops_beam

from common.request_entity import Request, RequestManager


class AcceptedResults(Enum):
  """ Result types that are valid for the pipeline. """
  SKIP = 1
  PASS = 2
  FAIL = 3
  CRASH = 4
  TIMEOUT = 5

class FilterTestResults(beam.DoFn):
  """ Filter data points with test results we don't support """
  def process(self, element):
    results = element['test_result']
    accepted = [r.value for r in AcceptedResults]
    if all(value in accepted for value in results):
      yield element

class GenerateNDBEntities(beam.CombineFn):
  """ Create an ndb entity for each test and store them in request manager """
  def create_accumulator(self):
    return []

  def add_input(self, accumulator, element):
    request = Request(master_name=element['master_name'],
                      builder_name=element['builder_name'],
                      build_number=element['build_number'],
                      step_name=element['step_name'],
                      test_name=element['test_name'],
                      test_results=element['test_result'])
    accumulator.append(request)
    return accumulator

  def merge_accumulators(self, accumulators):
    final_accumulator = self.create_accumulator()
    for accumulator in accumulators:
      final_accumulator += accumulator
    return final_accumulator

  def extract_output(self, accumulator):
    manager = RequestManager.load()
    for request in accumulator:
      manager.add_request(request)
    manager.save()
    return accumulator

class TriggerPipelineHandler(webapp2.RequestHandler):
  def get(self):  # pragma: no cover
    # Initial query takes only results that have failures in them
    # with the assumption that if PASS or SKIP is the first result,
    # then the entire test passed
    query = """
    SELECT
      master_name,
      builder_name,
      build_number,
      step_name,
      usec_since_epoch,
      t.test_name,
      t.actual as test_result
    FROM
      plx.google.chrome_infra.test_results.last7days,
      UNNEST(tests) AS t
    WHERE
      /* Only allow results results where last result is PASS and rest is not
         PASS. Also filter out results that just contain PASS */
      t.actual[offset(array_length(t.actual)-1)] = 2 AND
      (select count(a) from t.actual a where a != 2)
        = array_length(t.actual) - 1 AND
      array_length(t.actual) > 1 AND
      /* For now we are limiting to browser_tests but this will be extended
         to include all tests with results that fit our critera */
      step_name = "browser_tests"
    """

    pipeline = beam.Pipeline(argv=['--project', 'flake-predictor'])
    _ = (pipeline
         | chops_beam.BQRead(query)
         | beam.ParDo(FilterTestResults())
         | beam.CombineGlobally(GenerateNDBEntities())
    )
    result = pipeline.run()
    result.wait_until_finish()
