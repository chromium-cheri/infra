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
  def test_reset_expired_builds(self):
    self.mock(service, 'reset_expired_builds', mock.Mock())
    path = '/internal/cron/buildbucket/reset_expired_builds'
    response = self.test_app.get(path, headers={'X-AppEngine-Cron': 'true'})
    self.assertEquals(200, response.status_int)
    service.reset_expired_builds.assert_called_once_with()


class TaskBackfillTagIndexesTest(HandlerTest):
  task_url = '/internal/task/buildbucket/backfill-tag-index/'

  def post(self, payload, path_suffix='', headers=None):
    headers = headers or {}
    headers['X-AppEngine-QueueName'] = 'backfill-tag-index'
    return self.test_app.post(
        self.task_url + path_suffix,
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
      self.task_url + 'tags/buildset/shards/0/iterations/0',
      utils.encode_to_json({
        'action': 'segment',
        'tag': 'buildset',
        'shard_index': 0,
        'start': 1,
        'end': 4,
        'iteration': 0,
      }))
    enqueue.assert_any_call(
      'backfill-tag-index',
      self.task_url + 'tags/buildset/shards/1/iterations/0',
      utils.encode_to_json({
        'action': 'segment',
        'tag': 'buildset',
        'shard_index': 1,
        'start': 4,
        'end': 7,
        'iteration': 0,
      }))
    enqueue.assert_any_call(
      'backfill-tag-index',
      self.task_url + 'tags/buildset/shards/2/iterations/0',
      utils.encode_to_json({
        'action': 'segment',
        'tag': 'buildset',
        'shard_index': 2,
        'start': 7,
        'end': 10,
        'iteration': 0,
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
      'shard_index': 0,
      'start': 50,
      'end': 60,
      'limit': 5,
    })

    next_payload = enqueue.call_args_list[1][0][2]
    next_cursor = json.loads(next_payload).get('cursor')
    self.assertIsNotNone(next_cursor)
    enqueue.assert_any_call(
      'backfill-tag-index',
      self.task_url + 'tags/buildset/flush',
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
      'shard_index': 0,
      'start': 50,
      'end': 60,
      'cursor': next_cursor,
      'iteration': 1,
      'limit': 10.0,
    }
    enqueue.assert_any_call(
      'backfill-tag-index',
      self.task_url + 'tags/buildset/shards/0/iterations/1',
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
      'shard_index': 0,
      'start': 50,
      'end': 60,
      'limit': 5,
      'iteration': 54,
    })

    self.assertEqual(enqueue.call_count, 1)
    enqueue.assert_any_call(
      'backfill-tag-index',
      self.task_url + 'tags/buildset/flush',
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
      'shard_index': 0,
      'start': 50,
      'end': 60,
      'limit': 2,
      'iteration': 54,
    }, headers=headers)

    next_payload = enqueue.call_args_list[1][0][2]
    next_cursor = json.loads(next_payload).get('cursor')
    self.assertIsNotNone(next_cursor)
    enqueue.assert_any_call(
      'backfill-tag-index',
      self.task_url + 'tags/buildset/shards/0/iterations/55',
      utils.encode_to_json({
        'action': 'segment',
        'tag': 'buildset',
        'shard_index': 0,
        'start': 50,
        'end': 60,
        'cursor': next_cursor,
        'iteration': 55,
        'limit': 2,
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
