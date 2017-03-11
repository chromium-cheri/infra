# Copyright 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime
import json
import mock

from google.appengine.ext import ndb

from components import utils

from testing_utils import testing
import handlers
import main
import model
import service


class HandlerTest(testing.AppengineTestCase):
  @property
  def app_module(self):
    return main.create_backend_app()


class BuildBucketBackendHandlersTest(HandlerTest):
  @mock.patch('service.reset_expired_builds', autospec=True)
  def test_reset_expired_builds(self, reset_expired_builds):
    path = '/internal/cron/buildbucket/reset_expired_builds'
    response = self.test_app.get(path, headers={'X-AppEngine-Cron': 'true'})
    self.assertEquals(200, response.status_int)
    reset_expired_builds.assert_called_once_with()


class TaskBackfillTagIndexTest(HandlerTest):
  task_url = '/internal/task/buildbucket/backfill-tag-index/'

  def setUp(self):
    super(TaskBackfillTagIndexTest, self).setUp()
    self.orig_min_entry_limit = handlers.TaskBackfillTagIndex.MIN_ENTRY_LIMIT
    handlers.TaskBackfillTagIndex.MIN_ENTRY_LIMIT = 1

    self.now = datetime.datetime(2017, 1, 1)
    self.patch('components.utils.utcnow', side_effect=lambda: self.now)

  def tearDown(self):
    super(TaskBackfillTagIndexTest, self).tearDown()
    handlers.TaskBackfillTagIndex.MIN_ENTRY_LIMIT = self.orig_min_entry_limit

  def post(self, payload, headers=None):
    headers = headers or {}
    headers['X-AppEngine-QueueName'] = 'backfill-tag-index'
    return self.test_app.post(
        self.task_url + 'rest',
        utils.encode_to_json(payload),
        headers=headers)

  @mock.patch('handlers.enqueue_task_async')
  def test_start(self, enqueue):
    now = datetime.datetime(2017, 1, 1)
    ndb.put_multi([
      model.Build(
          id=i,
          bucket='chromium',
          create_time=now - datetime.timedelta(minutes=i))
      for i in xrange(1, 11)
    ])
    self.post({
      'action': 'start',
      'tag': 'buildset',
      'shards': 3,
    })

    enqueue.assert_any_call(
      'backfill-tag-index',
      self.task_url + 'tag:buildset-seg:0-percent:0',
      utils.encode_to_json({
        'action': 'segment',
        'tag': 'buildset',
        'seg_index': 0,
        'seg_start': 1,
        'seg_end': 4,
        'started_ts': utils.datetime_to_timestamp(self.now),
      }))
    enqueue.assert_any_call(
      'backfill-tag-index',
      self.task_url + 'tag:buildset-seg:1-percent:0',
      utils.encode_to_json({
        'action': 'segment',
        'tag': 'buildset',
        'seg_index': 1,
        'seg_start': 4,
        'seg_end': 7,
        'started_ts': utils.datetime_to_timestamp(self.now),
      }))
    enqueue.assert_any_call(
      'backfill-tag-index',
      self.task_url + 'tag:buildset-seg:2-percent:0',
      utils.encode_to_json({
        'action': 'segment',
        'tag': 'buildset',
        'seg_index': 2,
        'seg_start': 7,
        'seg_end': 10,
        'started_ts': utils.datetime_to_timestamp(self.now),
      }))

  @mock.patch('handlers.enqueue_task_async')
  def test_segment_partial(self, enqueue):
    ndb.put_multi([
      model.Build(
          id=i,
          bucket='chromium',
          tags=[
            'buildset:%d' % (i % 3),
            'a:b',
          ])
      for i in xrange(50, 60)
    ])
    self.post({
      'action': 'segment',
      'tag': 'buildset',
      'seg_index': 0,
      'seg_start': 50,
      'seg_end': 60,
      'started_ts': utils.datetime_to_timestamp(self.now),
      'limit': 5,
    })

    enqueue.assert_any_call(
      'backfill-tag-index',
      self.task_url + 'tag:buildset-flush',
      utils.encode_to_json({
        'action': 'flush',
        'tag': 'buildset',
        'new_entries': {
          '0': [
            {
              'bucket': 'chromium',
              'build_id': 51,
            },
            {
              'bucket': 'chromium',
              'build_id': 54,
            },
          ],
          '1': [
            {
              'bucket': 'chromium',
              'build_id': 52,
            },
          ],
          '2': [
            {
              'bucket': 'chromium',
              'build_id': 50,
            },
            {
              'bucket': 'chromium',
              'build_id': 53,
            },
          ],
        },
      })),

    expected_next_payload = {
      'action': 'segment',
      'tag': 'buildset',
      'seg_index': 0,
      'seg_start': 50,
      'seg_end': 60,
      'start_from': 55,
      'started_ts': utils.datetime_to_timestamp(self.now),
      'limit': 10.0,
    }
    enqueue.assert_any_call(
      'backfill-tag-index',
      self.task_url + 'tag:buildset-seg:0-percent:50',
      utils.encode_to_json(expected_next_payload))

    self.post(expected_next_payload)

  @mock.patch('handlers.enqueue_task_async')
  def test_segment_full(self, enqueue):
    ndb.put_multi([
      model.Build(id=i, bucket='chromium', tags=['buildset:%d' % (i % 3)])
      for i in xrange(50, 52)
    ])
    self.post({
      'action': 'segment',
      'tag': 'buildset',
      'seg_index': 0,
      'seg_start': 50,
      'seg_end': 60,
      'started_ts': utils.datetime_to_timestamp(self.now),
      'limit': 5,
    })

    self.assertEqual(enqueue.call_count, 1)
    enqueue.assert_any_call(
      'backfill-tag-index',
      self.task_url + 'tag:buildset-flush',
      utils.encode_to_json({
        'action': 'flush',
        'tag': 'buildset',
        'new_entries': {
          '0': [{
            'bucket': 'chromium',
            'build_id': 51,
          }],
          '2': [{
            'bucket': 'chromium',
            'build_id': 50,
          }],
        },
      }))

  @mock.patch('handlers.enqueue_task_async')
  def test_segment_attempt_2(self, enqueue):
    ndb.put_multi([
      model.Build(id=i, bucket='chromium', tags=['buildset:%d' % (i % 3)])
      for i in xrange(50, 60)
    ])
    headers = {
      'X-AppEngine-TaskExecutionCount': '1',
    }
    self.post({
      'action': 'segment',
      'tag': 'buildset',
      'seg_index': 0,
      'seg_start': 50,
      'seg_end': 60,
      'started_ts': utils.datetime_to_timestamp(self.now),
      'limit': 2,
    }, headers=headers)

    enqueue.assert_any_call(
      'backfill-tag-index',
      self.task_url + 'tag:buildset-seg:0-percent:10',
      utils.encode_to_json({
        'action': 'segment',
        'tag': 'buildset',
        'seg_index': 0,
        'seg_start': 50,
        'seg_end': 60,
        'start_from': 51,
        'started_ts': utils.datetime_to_timestamp(self.now),
        'limit': 1,
        'limit_growth': 0.5,
      }))

  def test_flush(self):
    model.TagIndex(id='buildset:0', entries=[
      model.TagIndexEntry(bucket='chormium', build_id=51),
    ]).put()
    model.TagIndex(id='buildset:2', entries=[
      model.TagIndexEntry(bucket='chormium', build_id=1),
      model.TagIndexEntry(bucket='chormium', build_id=100),
    ]).put()
    self.post({
      'action': 'flush',
      'tag': 'buildset',
      'new_entries': {
        '0': [{
          'bucket': 'chromium',
          'build_id': 51,
        }],
        '1': [{
          'bucket': 'chromium',
          'build_id': 52,
        }],
        '2': [{
          'bucket': 'chromium',
          'build_id': 50,
        }],
      },
    })

    idx0 = model.TagIndex.get_by_id('buildset:0')
    self.assertIsNotNone(idx0)
    self.assertEqual(len(idx0.entries), 1)
    self.assertEqual(idx0.entries[0].build_id, 51)

    idx2 = model.TagIndex.get_by_id('buildset:2')
    self.assertIsNotNone(idx2)
    self.assertEqual(len(idx2.entries), 3)
    self.assertEqual(idx2.entries[0].build_id, 100)
    self.assertEqual(idx2.entries[1].build_id, 50)
    self.assertEqual(idx2.entries[2].build_id, 1)
