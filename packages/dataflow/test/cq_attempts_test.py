# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import unittest

from dataflow import cq_attempts as job

from dataflow.common import aggregate_objects


class TestCQAttemptAccumulator(unittest.TestCase):
  def setUp(self):
    self.attempt_start_usec = 1493833887566000
    self.attempt_start_msec = self.attempt_start_usec / 1000
    self.timestamp_msec = 1493833887688
    self.earlier_timestamp = self.timestamp_msec - 1
    self.later_timestamp = self.timestamp_msec + 1
    self.combFn = job.CombineEventsToAttempt()
    self.actions_to_timestamp_fields = {
        job.ACTION_PATCH_START: ['first_start_msec', 'last_start_msec'],
        job.ACTION_PATCH_STOP: ['first_stop_msec', 'last_stop_msec'],
        job.ACTION_PATCH_COMMITTED: ['patch_committed_msec'],
        job.ACTION_PATCH_COMMITTING: ['patch_started_to_commit_msec'],
    }
    self.actions_to_logical_or_fields = {
        job.ACTION_PATCH_THROTTLED: 'was_throttled',
        job.ACTION_PATCH_COMMITTED: 'committed',
        job.ACTION_PATCH_TREE_CLOSED: 'waited_for_tree',
    }
    self.basic_accumulator = self.new_basic_accumulator()

  def new_basic_accumulator(self):
    basic_accumulator = aggregate_objects.CQAttempt()
    basic_accumulator.attempt_start_msec = self.attempt_start_msec
    for timestamp_fields in self.actions_to_timestamp_fields.values():
      for field in timestamp_fields:
        basic_accumulator.__dict__[field] = self.timestamp_msec
    return basic_accumulator

  def assert_timestamps_set_correctly(self, accumulator, timestamp_fields,
                                      expected_min, expected_max):
    for field in timestamp_fields:
      value = accumulator.__dict__.get(field)
      if field in self.combFn.min_timestamp_fields:
        self.assertEqual(value, expected_min)
      elif field in self.combFn.max_timestamp_fields:
        self.assertEqual(value, expected_max)
      else:
        self.fail("Unexpected timestamp field")

  def test_first_timestamp_for_action(self):
    for action, timestamp_fields in self.actions_to_timestamp_fields.items():
      accumulator = aggregate_objects.CQAttempt()
      rows = [{
          'attempt_start_usec': self.attempt_start_usec,
          'timestamp_millis': self.timestamp_msec,
          'action': action,
      }]
      accumulator = self.combFn.add_input(accumulator, rows)
      self.assert_timestamps_set_correctly(accumulator, timestamp_fields,
                                           self.timestamp_msec,
                                           self.timestamp_msec)

  def test_add_null_timestamp_for_action(self):
    for action, timestamp_fields in self.actions_to_timestamp_fields.items():
      rows = [{
          'attempt_start_usec': self.attempt_start_usec,
          'timestamp_millis': None,
          'action': action,
      }]
      self.combFn.add_input(self.basic_accumulator, rows)
      self.assert_timestamps_set_correctly(self.basic_accumulator,
                                           timestamp_fields,
                                           self.timestamp_msec,
                                           self.timestamp_msec)

  def test_add_earlier_timestamp_for_action(self):
    for action, timestamp_fields in self.actions_to_timestamp_fields.items():
      rows = [{
          'attempt_start_usec': self.attempt_start_usec,
          'timestamp_millis': self.earlier_timestamp,
          'action': action,
      }]
      self.combFn.add_input(self.basic_accumulator, rows)
      self.assert_timestamps_set_correctly(self.basic_accumulator,
                                           timestamp_fields,
                                           self.earlier_timestamp,
                                           self.timestamp_msec)

  def test_add_later_timestamp_for_action(self):
    for action, timestamp_fields in self.actions_to_timestamp_fields.items():
      rows = [{
          'attempt_start_usec': self.attempt_start_usec,
          'timestamp_millis': self.later_timestamp,
          'action': action,
      }]
      self.combFn.add_input(self.basic_accumulator, rows)
      self.assert_timestamps_set_correctly(self.basic_accumulator,
                                           timestamp_fields,
                                           self.timestamp_msec,
                                           self.later_timestamp)

  def test_add_logical_or_for_action(self):
    for action, field in self.actions_to_logical_or_fields.items():
      rows = [{
          'attempt_start_usec': self.attempt_start_usec,
          'timestamp_millis': self.timestamp_msec,
          'action': action,
      }]
      self.combFn.add_input(self.basic_accumulator, rows)
      self.assertTrue(self.basic_accumulator.__dict__.get(field))

  def test_merge_null_timestamp_for_action(self):
    another = aggregate_objects.CQAttempt()
    merged = self.combFn.merge_accumulators([self.basic_accumulator, another])
    for timestamp_fields in self.actions_to_timestamp_fields.values():
      self.assert_timestamps_set_correctly(merged, timestamp_fields,
                                           self.timestamp_msec,
                                           self.timestamp_msec)

  def test_merge_earlier_timestamp_for_action(self):
    for timestamp_fields in self.actions_to_timestamp_fields.values():
      another = self.new_basic_accumulator()
      for field in timestamp_fields:
        another.__dict__[field] = self.earlier_timestamp
      merged = self.combFn.merge_accumulators([self.basic_accumulator, another])
      self.assert_timestamps_set_correctly(merged, timestamp_fields,
                                           self.earlier_timestamp,
                                           self.timestamp_msec)

  def test_merge_later_timestamp_for_action(self):
    for timestamp_fields in self.actions_to_timestamp_fields.values():
      another = self.new_basic_accumulator()
      for field in timestamp_fields:
        another.__dict__[field] = self.later_timestamp
      merged = self.combFn.merge_accumulators([self.basic_accumulator, another])
      self.assert_timestamps_set_correctly(merged, timestamp_fields,
                                           self.timestamp_msec,
                                           self.later_timestamp)

  def test_merge_logical_or_for_action(self):
    for field in self.actions_to_logical_or_fields.values():
      self.assertFalse(self.basic_accumulator.__dict__.get(field))
      another = self.new_basic_accumulator()
      another.__dict__[field] = True
      merged = self.combFn.merge_accumulators([self.basic_accumulator, another])
      self.assertTrue(merged.__dict__.get(field))

if __name__ == '__main__':
  unittest.main()
