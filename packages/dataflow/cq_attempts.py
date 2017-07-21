# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import time

import apache_beam as beam

from dataflow.common import chops_beam
from dataflow.common import aggregate_objects


ACTION_PATCH_START = 'PATCH_START'
ACTION_PATCH_COMMITTED = 'PATCH_COMMITTED'
ACTION_PATCH_COMMITTING = 'ACTION_PATCH_COMMITTING'
ACTION_PATCH_STOP = 'PATCH_STOP'
ACTION_PATCH_THROTTLED = 'PATCH_THROTTLED'
ACTION_PATCH_TREE_CLOSED = 'PATCH_TREE_CLOSED'


class CombineEventsToAttempt(beam.CombineFn):
  def __init__(self):
    super(CombineEventsToAttempt, self).__init__()
    self.action_affects_fields = {
        ACTION_PATCH_START: ['first_start_msec', 'last_start_msec'],
        ACTION_PATCH_STOP: ['first_stop_msec', 'last_stop_msec'],
        ACTION_PATCH_COMMITTED: ['patch_committed_msec', 'committed'],
        ACTION_PATCH_COMMITTING: ['patch_started_to_commit_msec'],
        ACTION_PATCH_THROTTLED: ['was_throttled'],
        ACTION_PATCH_TREE_CLOSED: ['waited_for_tree'],
    }
    self.min_timestamp_fields = [
        'first_start_msec',
        'first_stop_msec',
        'patch_committed_msec',
        'patch_started_to_commit_msec',
    ]
    self.max_timestamp_fields = [
        'last_start_msec',
        'last_stop_msec',
    ]
    self.logical_or_fields = [
        'committed',
        'was_throttled',
        'waited_for_tree',
    ]

  def create_accumulator(self):
    return aggregate_objects.CQAttempt()

  @staticmethod
  def choose_min(old, new):
    if new is not None and (old is None or new < old):
      return new
    return old

  def add_input(self, accumulator, input_rows):
    for row in input_rows:
      if row.get('attempt_start_usec') is None:
        logging.warn('recieved row with null attempt_start_usec: %s', row)
        continue

      timestamp = row.get('timestamp_millis')
      if timestamp is None:
        logging.warn('recieved raw with null timestamp: %s', row)
        continue

      attempt_start_msec = row.get('attempt_start_usec') / 1000
      assert (accumulator.attempt_start_msec is None or
              accumulator.attempt_start_msec == attempt_start_msec)
      accumulator.attempt_start_msec = attempt_start_msec

      action = row.get('action')
      affected_fields = self.action_affects_fields[action]
      for field in affected_fields:
        if field in self.min_timestamp_fields:
          accumulator.__dict__[field] = self.choose_min(
              accumulator.__dict__.get(field), timestamp)
        if field in self.max_timestamp_fields:
          accumulator.__dict__[field] = max(accumulator.__dict__.get(field),
                                            timestamp)
        if field in self.logical_or_fields:
          accumulator.__dict__[field] = True

    return accumulator

  def merge_accumulators(self, accumulators):
    accumulators = list(accumulators)
    if len(accumulators) == 0:
      return aggregate_objects.CQAttempt()
    if len(accumulators) == 1:
      return accumulators[0]
    merged = accumulators[0]
    for a in accumulators[1:]:
      for field in self.min_timestamp_fields:
        merged.__dict__[field] = self.choose_min(merged.__dict__.get(field),
                                                 a.__dict__.get(field))
      for field in self.max_timestamp_fields:
        merged.__dict__[field] = max(merged.__dict__.get(field),
                                     a.__dict__.get(field))
      for field in self.logical_or_fields:
        merged.__dict__[field] = (merged.__dict__.get(field) |
                                  a.__dict__.get(field))

    return merged

  def extract_output(self, a):
    return a.as_bigquery_row()


def main():
  q = ('SELECT timestamp_millis, action, attempt_start_usec '
       'FROM `chrome-infra-events.raw_events.cq` '
       'WHERE timestamp_micros(attempt_start_usec) > '
       '  timestamp_sub(current_timestamp, interval 24 hour)')
  p = chops_beam.EventsPipeline()
  _ = (p
   | chops_beam.BQRead(q)
   | beam.Map(lambda e: (e['attempt_start_usec'], e))
   | beam.GroupByKey()
   | beam.CombinePerKey(CombineEventsToAttempt())
   | beam.Map(lambda (k, v): v)
   | chops_beam.BQWrite('cq_attempts'))
  p.run()


if __name__ == '__main__':
  main()
