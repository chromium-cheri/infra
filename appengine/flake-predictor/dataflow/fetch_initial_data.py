# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


import logging
import os
import sys
import webapp2

from aenum import Enum
from common.request_entity import Request, RequestManager

sys.path.insert(0, os.path.join(
  os.path.dirname(os.path.dirname(__file__)), 'third_party'))

import apache_beam as beam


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
    if all(value in accepted for value in results) == True:
      yield element

class GenerateNDBEntities(beam.CombineFn):
  """ Create an ndb entity for each test and store them in request manager """
  def create_accumulator(self):
    return {}

  def add_input(self, accumulator, element):
    request = Request(master_name=element['master_name'],
                      builder_name=element['builder_name'],
                      build_number=element['build_number'],
                      step_name=element['step_name'],
                      test_name=element['test_name'],
                      test_results=element['test_result'])
    accumulator[len(accumulator) + 1] = request
    return accumulator

  def merge_accumulators(self, accumulators):
    accumulator = accumulators[0]
    manager = RequestManager.load()
    for key in accumulator.keys():
      manager.add_request(accumulator[key])
    manager.save()
    return accumulator

  def extract_output(self, accumulator):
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
      (t.actual[OFFSET(0)] = 3        /*FAIL*/
      OR t.actual[OFFSET(0)] = 4      /*CRASH*/
      OR t.actual[OFFSET(0)] = 5)     /*TIMEOUT*/
      AND (t.expected[OFFSET(0)] = 2) /* PASS */
      /* For now we are limiting to browser_tests but this will be extended
         to include all tests eventually. */
      AND (step_name = "browser_tests"
      OR step_name = "browser_tests (with patch)")
    """

    pipeline = beam.Pipeline(argv=['--project', 'flake-predictor'])
    _ = (pipeline
         | beam.io.Read(beam.io.BigQuerySource(query=query,
                                               flatten_results=False,
                                               use_standard_sql=True))
         | beam.ParDo(FilterTestResults())
         | beam.CombineGlobally(GenerateNDBEntities())
    )
    pipeline.run()
