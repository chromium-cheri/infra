# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


import apache_beam as beam
import logging
import webapp2

from aenum import Enum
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
    if (all(value in accepted for value in results) == True):
      yield element

class GenerateNDBEntities(beam.DoFn):
  """ Create an ndb entity for each test and store them in request manager """
  def process(self, element):
    logging.info('Starting to add entities')
    manager = RequestManager.load()
    request = Request(master_name=element['master_name'],
                      builder_name=element['builder_name'],
                      build_number=element['build_number'],
                      step_name=element['step_name'],
                      test_name=element['test_name'],
                      test_results=element['test_result'])
    manager.add_request(request)
    manager.save()
    yield element

class FetchInitialDataHandler(webapp2.RequestHandler):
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
      AND (step_name = "browser_tests"
      OR step_name = "browser_tests (with patch)")
    """

    pipeline = beam.Pipeline(argv=['--project', 'flake-predictor'])
    _ = (pipeline
         # Read data from BigQuery, read as dictionaries
         | beam.io.Read(beam.io.BigQuerySource(query=query,
                                               flatten_results=False,
                                               use_standard_sql=True))
         | beam.ParDo(FilterTestResults())
         | beam.ParDo(GenerateNDBEntities())
    )
    pipeline.run()
