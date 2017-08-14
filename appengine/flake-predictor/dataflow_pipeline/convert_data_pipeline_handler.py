# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


import datetime
import logging
import os
import sys
import webapp2

sys.path.insert(0, os.path.join(
  os.path.dirname(os.path.dirname(__file__)), 'third_party'))

import apache_beam as beam
from dataflow.common import chops_beam

from common import snippets
from common.request_entity import Request, RequestManager


FLAKINESS_THRESHOLD_MIN = 0.01
FLAKINESS_THRESHOLD_MAX = 0.99
BUCKET = 'gs://flake-predictor-data/training-data/'
ORDER = ['label', 'master_name', 'builder_name', 'build_number', 'step_name',
         'test_name', 'test_result', 'output_snippet']


def extract_elements_into_pairs():
  """Get data for each test from ndb and put them in key-value pairs"""
  elements = []
  manager = RequestManager.load()
  for ndb_key in manager.completed:
    entity = ndb_key.get()
    key = {'master_name': entity.master_name,
           'builder_name': entity.builder_name,
           'build_number': entity.build_number,
           'step_name': entity.step_name}
    value = {'test_name': entity.test_name,
             'test_results': entity.test_results,
             'swarming_response': entity.swarming_response}
    elements.append((key, value))
  manager.delete()
  return elements

class GetOutputSnippet(beam.DoFn):
  """Get the output snippet for each test"""
  def process(self, element):
    key = element[0]
    values = element[1]
    test_names = [value['test_name'] for value in values]

    output_snippets = snippets.get_processed_output_snippet_batch(
        key['master_name'], key['builder_name'], key['build_number'],
        key['step_name'], test_names)

    for value in values:
      element = {'master_name': key['master_name'],
                 'builder_name': key['builder_name'],
                 'build_number': key['build_number'],
                 'step_name': key['step_name'],
                 'test_name': value['test_name'],
                 'test_results': value['test_results'],
                 'swarming_response': value['swarming_response'],
                 'output_snippet': output_snippets[value['test_name']]}
      yield element

class GenerateLabels(beam.DoFn):
  """Generate labels from number of passes and fails in swarming rerun

  An element is labeled flaky if there was at least 1 failure and 1 pass in the
  reruns. Labels are 1 and 0 where 1 is flaky and 0 is not flaky. If the number
  of passes and fails cannot be extracted from the element, the element is
  discarded.
  """
  def process(self, element):
    num_rerun_fails = element['swarming_response']['fail_count']
    reruns = element['swarming_response']['total_reruns']
    try:
      flakiness = float(num_rerun_fails) / float(reruns)
      is_flaky = (flakiness >= FLAKINESS_THRESHOLD_MIN and
                  flakiness <= FLAKINESS_THRESHOLD_MAX)
      label = 1 if is_flaky else 0
      element['label'] = label
      yield element
    except ValueError:
      logging.error(
          'Could not convert swarming response fields to floats.')

class ConvertToCSV(beam.CombineFn):
  """Convert elements to CSV format to be written out"""
  def create_accumulator(self):
    return []

  def add_input(self, accumulator, element):
    element_string = []
    for header in ORDER:
      element_string.append(element[header])
    accumulator.append(','.join(element_string) + '\n')
    return accumulator

  def merge_accumulators(self, accumulators):
    return sum(accumulators, [])

  def extract_output(self, accumulator):
    accumulator.insert(0, ' '.join(ORDER) + '\n')
    return accumulator

class ConvertDataPipelineHandler(webapp2.RequestHandler):
  def get(self):
    elements = extract_elements_into_pairs()
    file_name = (
        'training-data-' +  datetime.datetime.utcnow().strftime('%Y-%m-%d'))
    pipeline = chops_beam.EventsPipeline()
    _ = (pipeline
         | beam.Create(elements)
         | beam.GroupByKey()
         | beam.ParDo(GetOutputSnippet())
         | beam.ParDo(GenerateLabels())
         | beam.CombineGlobally(ConvertToCSV())
         | beam.io.WriteToText(BUCKET + file_name)
    )
