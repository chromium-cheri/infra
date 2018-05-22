# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime
import json
import mock

from google.appengine.api import taskqueue
from google.appengine.ext import ndb

import webtest

from components import pubsub
from testing_utils import testing

from test import test_util
import api_common
import main
import model
import notifications


class NotificationsTest(testing.AppengineTestCase):

  def setUp(self):
    super(NotificationsTest, self).setUp()

    self.app = webtest.TestApp(
        main.create_backend_app(), extra_environ={'REMOTE_ADDR': '127.0.0.1'})

    self.patch(
        'notifications.enqueue_tasks_async',
        autospec=True,
        return_value=test_util.future(None))
    self.patch(
        'bq.enqueue_pull_task_async',
        autospec=True,
        return_value=test_util.future(None))

    self.patch(
        'google.appengine.api.app_identity.get_default_version_hostname',
        return_value='buildbucket.example.com',
        autospec=True)

    self.patch(
        'components.utils.utcnow', return_value=datetime.datetime(2017, 1, 1))

    self.patch('components.pubsub.publish', autospec=True)

  def test_no_pubsub_callback(self):
    build = model.Build(
        id=1,
        bucket='chromium',
        create_time=datetime.datetime(2017, 1, 1),
    )

    @ndb.transactional
    def txn():
      build.put()
      notifications.enqueue_notifications_async(build).get_result()

    txn()

    (queue_name, tasks), _ = notifications.enqueue_tasks_async.call_args
    self.assertEqual(queue_name, 'backend-default')
    self.assertEqual(len(tasks), 1)
    t = tasks[0]
    self.assertEqual(t.url, '/internal/task/buildbucket/pubsub')
    self.assertEqual(
        t.headers['Pubsub-Topic'],
        'projects/testbed-test/topics/builds')
    self.assertEqual(
        t.headers['Pubsub-Attrs'],
        json.dumps({'build_id': '1'}))
    self.assertEqual(t.payload, json.dumps(
        {
            'build': api_common.build_to_dict(build),
            'hostname': 'buildbucket.example.com',
        },
        sort_keys=True))

  def test_callback(self):
    build = model.Build(
        id=1,
        bucket='chromium',
        create_time=datetime.datetime(2017, 1, 1),
        pubsub_callback=model.PubSubCallback(
            topic='projects/example/topics/buildbucket',
            user_data='hello',
            auth_token='secret',
        ),
    )

    @ndb.transactional
    def txn():
      build.put()
      notifications.enqueue_notifications_async(build).get_result()

    txn()

    (queue_name, tasks), _ = notifications.enqueue_tasks_async.call_args
    self.assertEqual(queue_name, 'backend-default')
    self.assertEqual(len(tasks), 2)
    t = tasks[1]
    self.assertEqual(
        t.headers['Pubsub-Attrs'],
        json.dumps({'build_id': '1', 'auth_token': 'secret'}))
    self.assertEqual(json.loads(t.payload)['user_data'], 'hello')
