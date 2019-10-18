#!/usr/bin/env python
# Copyright 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Unit tests for async_push.py."""

import collections
import contextlib
import datetime
import itertools
import json
import logging
import os
import threading
import time
import unittest
import urllib

import mock

from testing_support import auto_stub
from testing_support import trial_dir

from infra_libs import bqh
from infra_libs import event_mon

from infra_internal.services.cq import async_push
from infra_internal.services.cq import zulu
from infra_internal.services.cq.test import gerrit_fakes
from infra_internal.services.cq.test import mocks
from infra_internal.services.cq.test import test_utils
from infra_internal.services.cq.verification import tryjob_utils
from infra_internal.services.cq.verification.base import VerifierState


class LegacyCQStatusPacketTest(unittest.TestCase):
  def test_packet(self):
    self.assertEquals({
        'tags': ['a', 'b', 'c'],
        'fields': {'x': 'y'},
    }, async_push._LegacyCQStatusPacket({'x': 'y'}, ['a', 'b', 'c']).to_dict())

    self.assertEquals({
        'tags': ['a', 'b', 'c', 'x=y'],
        'fields': {'x': 'y'},
    }, async_push._LegacyCQStatusPacket({'x': 'y'}, ['a', 'b', 'c'],
                               tag_fields=True).to_dict())
    self.assertEquals({
        'tags': ['a', 'b', 'c', 'x1=y1', 'x2=y2'],
        'fields': {'x1': 'y1', 'x2': 'y2', 'x3': 'y3'},
    }, async_push._LegacyCQStatusPacket(
        {'x1': 'y1', 'x2': 'y2', 'x3': 'y3'},
        ['a', 'b', 'c'],
        tag_fields=['x1', 'x2']).to_dict())

    self.assertEquals({
        'tags': [],
        'fields': {'date': '2014-08-20 00:00:00+00:00', 'list': [1, 2],
                   'long integer like on 32-bit machine': long(123)},
    }, async_push._LegacyCQStatusPacket(
        {'date': zulu.utc(2014, 8, 20), 'list': [1, 2],
         'long integer like on 32-bit machine': long(123)}, []).to_dict())

    d = collections.defaultdict(int)
    d['foo'] += 1
    d['unicode'] = u'\u0371'
    self.assertEquals({
        'tags': [],
        'fields': {'foo': 1, 'unicode': u'\u0371'},
    }, async_push._LegacyCQStatusPacket(d).to_dict())


class AsyncPushTest(mocks.TestCase):
  """Reuse self.status_app from mocks.TestCase for testing AsyncPush."""

  def setUp(self):
    super(AsyncPushTest, self).setUp()
    self.now = 1498260228
    self.now_millis = self.now * 1000
    self.status_app._now = lambda: self.now

  def test_send_patch_event_success(self):
    actions = list(async_push.PATCH_EVENTS_SIMPLE)
    attempt = mocks.AttemptMock()
    for action in actions:
      self.status_app.send_patch_event(attempt, action, 'Simple message')
      cq_action = async_push.CQAction.from_status(action)
      # Not all of these event are actually sent to BQ.
      if not self.status_app.is_blacklisted_for_bigquery(cq_action.value):
        last_event = self.get_bigquery_events()[-1]
        self.assertEqual(last_event.action, cq_action.value)
    self.assertEqual(self.status_app.pop_actions(), actions)
    return self.get_events_for_expectations()

  def test_send_patch_event_bad_action(self):
    attempt = mocks.AttemptMock()
    with self.assertRaises(AssertionError):
      self.status_app.send_patch_event(attempt, 'bad_action')

  def test_send_patch_failed_event(self):
    attempt = mocks.AttemptMock()
    builder = 'builder'
    build_id = 123
    attempt.set_failed_verification(
        'try job', 'failed_jobs', [{
          'bucket': 'luci.p.try',
          'builder': builder,
          'build_id': build_id,
          'failure_type': 'INFRA_FAILURE',
        }])
    self.status_app.send_patch_failed_event(attempt, message='Bad luck')
    self.assertEqual(self.status_app.pop_actions(), ['patch_failed'])

    expected_failure_reason = {
        'verifier': 'TRY_JOB',
        'fail_type': 'FAILED_JOBS',
        'failed_try_jobs': [
            {
              'master': 'luci.p.try',
              'builder': builder,
              'build_id': build_id,
              'fail_type': 'FAIL_TYPE_INFRA',
            }
        ]
    }
    self.assertEqual(self.get_bigquery_events()[0].failure_reason,
                     expected_failure_reason)
    return self.get_events_for_expectations()

  def test_send_verifier_event_successful(self):
    actions = list(async_push.VERIFIER_EVENTS_SIMPLE)
    attempt = mocks.AttemptMock()
    for action in actions:
      self.status_app.send_verifier_event(
          attempt, 'try job', action, 'Simple message')

      cq_action = async_push.CQAction.from_status(action)
      if not self.status_app.is_blacklisted_for_bigquery(cq_action.value):
        last_event = self.get_bigquery_events()[-1]
        self.assertEqual(last_event.action, cq_action.value)
    self.assertEqual(self.status_app.pop_actions(), actions)
    return self.get_events_for_expectations()

  def test_send_verifier_event_bad_action(self):
    attempt = mocks.AttemptMock()
    with self.assertRaises(AssertionError):
      self.status_app.send_verifier_event(attempt, 'try job', 'bad_action')

  def test_send_verifier_trigger(self):
    attempt = mocks.AttemptMock()
    trybots = test_utils.make_try_job_config('''
        builders { name: "proj/try/bot1" }
        builders { name: "proj/try/bot2" }
        builders { name: "proj/try/bot3" }
    ''')
    required_build_set = tryjob_utils.RequiredBuildSet.from_verifier_config(
        trybots)
    self.status_app.send_verifier_trigger(
        attempt, 'try job', required_build_set)
    self.assertEqual(self.status_app.pop_actions(), ['verifier_trigger'])
    self.assertEqual(self.get_bigquery_events()[0].action, 'VERIFIER_TRIGGER')
    return self.get_events_for_expectations()

  def send_verifier_jobs_update(
      self, delete_build_details_keys=None, attempt=None):
    if attempt is None:
      attempt = mocks.AttemptMock(123, 4)
      attempt.get_try_job_valid_patchsets = lambda: [2, 3, 4]
    generic_build_details = {
      'builder': 'bot1',
      'bucket': 'luci.p.try',
      'category': '',
      'created_ts': '2015-11-29 10:55:30.501000+00:00',
      'url': 'http://ci.chromium.org/b/123',
      'status_changed_ts': '2015-11-29 10:59:00.123456+00:00',
      'build_properties': {},
      'result': -1,
    }
    for attr in (delete_build_details_keys or []):
      del generic_build_details[attr]

    # Create two builds for the same builder: one that failed and a retry
    # that's still in progress.
    failed_build_id = '8981779097466040751'
    failed_build_details = generic_build_details.copy()
    failed_build_details['build_id'] = failed_build_id
    running_build_id = '8981779097466040752'
    running_build_details = generic_build_details.copy()
    running_build_details['build_id'] = running_build_id

    jobs_by_builder = {'luci.p.try:bot1': tryjob_utils.Job(
        state=tryjob_utils.Job.RUNNING, quota=0,
        builds=[running_build_details],
        prev_builds=[failed_build_details]),
    }
    self.status_app.send_verifier_jobs_update(
          attempt, 'try job', jobs_by_builder)
    self.assertEqual(
        [int(failed_build_id), int(running_build_id)],
        self.get_bigquery_events()[0].contributing_buildbucket_ids)
    return self.get_events_for_expectations()

  def test_send_verifier_jobs_update_validation(self):
    with self.assertRaises(AssertionError):
      self.send_verifier_jobs_update(
          delete_build_details_keys=['result', 'created_ts'])

  def test_send_verifier_jobs_update_legacy(self):
    self.assertTrue(self.send_verifier_jobs_update())
    packets = self.status_app.pop_packets()
    self.assertEqual(len(packets), 1)
    self.assertEqual(packets[0].fields['action'], 'verifier_jobs_update')
    return [p.to_dict() for p in packets]

  def test_verifier_jobs_update_multi_cl(self):
    attempt = gerrit_fakes.attempt([
        gerrit_fakes.cqed(number=11),
        gerrit_fakes.cqed(number=12),
    ])
    self.assertTrue(self.send_verifier_jobs_update(attempt=attempt))

    events = self.get_events_for_expectations()
    self.assertEqual(len(events['bigquery']), 2)
    attempt_keys = set(e['attempt_key'] for e in events['bigquery'])
    self.assertEqual(len(attempt_keys), 1)
    packets = self.status_app.pop_packets()
    self.assertEqual(len(packets), 2)
    events['legacy'] = [p.to_dict() for p in packets]
    return events

  def test_send_verifier_result(self):
    attempt = mocks.AttemptMock(123, 4)
    self.status_app.send_verifier_result(attempt, 'try job', 'pass', 2)
    self.status_app.send_verifier_result(attempt, 'try job', 'fail', 1)
    self.assertEqual(
        self.status_app.pop_actions(), ['verifier_pass', 'verifier_fail'])

    sent_bq_events = self.get_bigquery_events()
    self.assertEqual(1, len(sent_bq_events))  # Only verifier_pass is sent.
    self.assertEqual(sent_bq_events[0].patchset, '4')
    self.assertIsNone(sent_bq_events[0].failure_reason)
    return self.get_events_for_expectations()

  @mock.patch('infra_libs.httplib2_utils.InstrumentedHttp', autospec=True)
  def test_basic(self, _):
    ap = async_push.AsyncPush('url', 'password', '/post')
    ap._enqueue_legacy_event(async_push._LegacyCQStatusPacket(fields={
      'a': 1,
      'b': datetime.datetime(2017,4,29)
    }))
    ap.close()
    expected_body = urllib.urlencode([
      ('p', '{"fields": {"a": 1, "b": "2017-04-29 00:00:00"}, "tags": []}'),
      ('password', 'password'),
    ])
    ap._http.request.assert_called_with('url/post', 'POST', body=expected_body)

  @mock.patch('infra_libs.httplib2_utils.InstrumentedHttp', autospec=True)
  def test_sent_data(self, _):
    # This is a regression test from high level API call to what is actually
    # being sent. It's not supposed to be highly readably, but rather to prevent
    # future refactorings from causing regressions.
    ap = async_push.AsyncPush('https://example.com/', 'pwd123')
    ap._now = lambda: 1498260228
    ap.send_verifier_event(self.attempt, 'new-verifier', 'verifier_error')
    # Wait for queue to be processed to avoid flaky tests.
    ap._async_cq_status_sender._queue.join()
    ap.close()

    self.assertEqual(len(ap._http.request.mock_calls), 1)
    call = ap._http.request.mock_calls[0]
    _, args, kwargs = call
    self.assertEqual(args, ('https://example.com/post', 'POST'))
    self.assertEqual(kwargs.keys(), ['body'])
    return kwargs['body']


class AsyncBatchProcessTest(auto_stub.TestCase):

  def setUp(self):
    super(AsyncBatchProcessTest, self).setUp()
    self.done_batches = []
    self.batch_processed_condition = threading.Condition()
    self.test_max_wait_time = 1

  def process_batch(self, batch):
    with self.batch_processed_condition:
      self.done_batches.append(batch)
      self.batch_processed_condition.notify_all()

  @contextlib.contextmanager
  def run_async_batcher(self, name='a', max_batch_size=3, process_batch=None):
    batcher = async_push._AsyncBatchProcessor(
        name, max_batch_size, process_batch or self.process_batch)
    self.assertTrue(batcher._thread.is_alive())
    raised = False
    try:
      yield batcher
    except:
      raised = True
      raise
    finally:
      batcher.close()
      if batcher._thread.is_alive():
        if raised:
          logging.error('thread is still alive')
        else:
          assert False, 'thread is still alive'

  def test_stops(self):
    with self.run_async_batcher() as batcher:
      self.assertTrue(batcher._thread.is_alive())
    self.assertFalse(batcher._thread.is_alive())

  def test_stops_after_processing_all_outstanding_events(self):
    with self.run_async_batcher(max_batch_size=1) as batcher:
      for i in xrange(10, 20):
        batcher.enqueue(i)
      # Multiple calls to close() are OK (this + when exiting `with` block).
      batcher.close()
      # These items will be enqued, but they shouldn't be executed.
      for i in xrange(30, 40):
        batcher.enqueue(i)
    self.assertEqual(list(itertools.chain(*self.done_batches)), range(10, 20))

  def test_waiting_on_processed_items_without_closing(self):
    with self.run_async_batcher(max_batch_size=3) as batcher:
      for i in xrange(10, 20):
        batcher.enqueue(i)
      batcher._queue.join()
      self.assertEqual(list(itertools.chain(*self.done_batches)), range(10, 20))
      for i in xrange(20, 30):
        batcher.enqueue(i)
      # batcher.close() is called here upon exit from `with` block.
    self.assertEqual(list(itertools.chain(*self.done_batches)), range(10, 30))

  def test_limit_batch_size(self):
    with self.run_async_batcher(max_batch_size=3) as batcher:
      for i in xrange(10):
        batcher.enqueue(i)
      batcher._queue.join()
    self.assertEqual(list(itertools.chain(*self.done_batches)), range(10))
    self.assertLess(max(len(batch) for batch in self.done_batches), 3+1)

  def test_failures_are_ignored(self):
    process_batch = mock.Mock(side_effect=[
      Exception('nuts'), None, None, Exception('tree'), None])
    with self.run_async_batcher(max_batch_size=1,
                                process_batch=process_batch) as batcher:
      for i in xrange(5):
        batcher.enqueue(i)
      batcher._queue.join()
    process_batch.assert_has_calls([
      mock.call([0]),
      mock.call([1]),
      mock.call([2]),
      mock.call([3]),
      mock.call([4]),
    ])
