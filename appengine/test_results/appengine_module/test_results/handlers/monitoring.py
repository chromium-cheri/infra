# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json
import logging
import webapp2

from google.appengine.ext import db
from google.appengine.api import taskqueue

from appengine_module.test_results.handlers import util
from appengine_module.test_results.model.jsonresults import JsonResults
from appengine_module.test_results.model.testfile import TestFile
from appengine_module.test_results.model.testlocation import TestLocation
from infra_libs import ts_mon
from infra_libs import event_mon


class EventMonUploader(webapp2.RequestHandler):
  num_test_results = ts_mon.CounterMetric(
      'test_results/num_test_results',
      'Number of reported test results',
      [ts_mon.StringField('result_type'),
       ts_mon.StringField('master'),
       ts_mon.StringField('builder'),
       ts_mon.StringField('test_type')])

  @staticmethod
  def _find_new_locations(locations):
    test_names = sorted(locations.keys())
    loc_entities = TestLocation.get_by_key_name(test_names)
    new_locations = {}
    for i, loc_entity in enumerate(loc_entities):
      test_name = test_names[i]
      location = locations[test_name]
      if (loc_entity is None or loc_entity.file != location.get('file') or
          loc_entity.line != location.get('line')):
        new_locations[test_name] = location
        # We don't want to block on put operations and should some of them fail,
        # we'll just end up reporting some locations a few times, which is
        # acceptable unless it starts to happen to frequently. See
        # https://crbug.com/740554 for more details.
        db.put_async(TestLocation(key_name=test_name, file=location.get('file'),
                                  line=location.get('line')))

        # Limit number of reported test locations to avoid exceeding 10MiB
        # request limit on the event_mon endpoint. The missing test locations
        # will be still reported when these tests are run again. Eventually the
        # number of new locations will decrease sufficiently that this check
        # will be rarely used and thus all test locations will be reported
        # promptly.
        if len(new_locations) >= 1000:
          logging.warn(
              'Found over 1000 new test locations after processing %d reported '
              'locations from total %d. Ignoring the rest to avoid exceeding '
              'request size.', i+1, len(loc_entities))
          break

    return new_locations

  def add_test_locations(self, event):
    # Find new test locations and report them if any.
    test_locs = self.file_json.get('test_locations') or {}
    logging.debug(
        'Filtering out new test locations reported from master %s, builder %s, '
        'build %s, step_name %s', self.master, self.builder, self.build_number,
        self.step_name)
    new_test_locs = self._find_new_locations(test_locs)
    logging.debug('Found %d new locations', len(new_test_locs))
    if new_test_locs:
      test_locations = event.proto.test_locations_event
      test_locations.bucket_name = self.master
      test_locations.builder_name = self.builder
      test_locations.build_number = int(self.build_number)
      test_locations.step_name = self.step_name
      if 'seconds_since_epoch' in self.file_json:
        test_locations.usec_since_epoch = long(
            float(self.file_json['seconds_since_epoch']) * 1000 * 1000)

      for name, loc in new_test_locs.iteritems():
        location = test_locations.locations.add()
        location.test_name = name
        location.file = loc['file']
        location.line = int(loc['line'])

  def add_test_results(self, event):
    test_results = event.proto.test_results
    test_results.master_name = self.master
    test_results.builder_name = self.builder
    test_results.build_number = int(self.build_number)
    test_results.test_type = self.test_type
    test_results.step_name = self.step_name
    if 'interrupted' in self.file_json:
      test_results.interrupted = self.file_json['interrupted']
    if 'version' in self.file_json:
      test_results.version = self.file_json['version']
    if 'seconds_since_epoch' in self.file_json:
      test_results.usec_since_epoch = long(
          float(self.file_json['seconds_since_epoch']) * 1000 * 1000)

    def convert_test_result_type(json_val):
      self.num_test_results.increment({
          'result_type': json_val, 'master': self.master,
          'builder': self.builder, 'test_type': self.test_type})
      try:
        return (event_mon.protos.chrome_infra_log_pb2.TestResultsEvent.
                TestResultType.Value(json_val.upper().replace('+', '_')))
      except ValueError:
        return event_mon.protos.chrome_infra_log_pb2.TestResultsEvent.UNKNOWN

    tests = util.flatten_tests_trie(
        self.file_json.get('tests', {}),
        self.file_json.get('path_delimiter', '/'))
    for name, test in tests.iteritems():
      test_result = test_results.tests.add()
      test_result.test_name = name
      test_result.actual.extend(
          convert_test_result_type(res) for res in test['actual'])
      test_result.expected.extend(
          convert_test_result_type(res) for res in test['expected'])

  def parse_request(self):
    if not self.request.body:
      logging.error('Missing request payload')
      self.response.set_status(400)
      return False

    try:
      payload = json.loads(self.request.body)
    except ValueError:
      logging.error('Failed to parse request payload as JSON')
      self.response.set_status(400)
      return False

    # Retrieve test json from datastore based on task parameters.
    self.master = payload.get('master')
    self.builder = payload.get('builder')
    self.build_number = payload.get('build_number')
    self.test_type = payload.get('test_type')
    self.step_name = payload.get('step_name')
    if (not self.master or not self.builder or self.build_number is None or
        not self.test_type or not self.step_name):
      logging.error(
          'Missing required parameters: (master=%s, builder=%s, '
          'build_number=%s, test_type=%s, step_name=%s)' %
          (self.master, self.builder, self.build_number, self.test_type,
           self.step_name))
      self.response.set_status(400)
      return False

    files = TestFile.get_files(
        self.master, self.builder, self.test_type, self.build_number,
        'full_results.json', load_data=True, limit=1)
    if not files:
      logging.error('Failed to find full_results.json for (%s, %s, %s, %s)' % (
                    self.master, self.builder, self.build_number,
                    self.test_type))
      self.response.set_status(404)
      return False

    self.file_json = JsonResults.load_json(files[0].data)
    return True

  def post(self):
    if self.parse_request():
      event = event_mon.Event('POINT')
      self.add_test_results(event)
      self.add_test_locations(event)
      event.send()
