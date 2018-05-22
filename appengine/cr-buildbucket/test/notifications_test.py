# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime
import json

from google.appengine.ext import ndb

import webtest

from components import auth
from testing_utils import testing

from proto import common_pb2
from proto import notification_pb2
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

    self.build = model.Build(
        id=1,
        project='chromium',
        bucket='luci.chromium.try',
        parameters={
            model.BUILDER_PARAMETER: 'linux-rel',
        },
        created_by=auth.Identity('user', 'john@example.com'),
        status=model.BuildStatus.COMPLETED,
        result=model.BuildResult.SUCCESS,
        create_time=datetime.datetime(2017, 1, 1),
        complete_time=datetime.datetime(2017, 1, 2),
    )

  def test_pubsub(self):
    @ndb.transactional
    def txn():
      self.build.put()
      notifications.enqueue_notifications_async(self.build).get_result()

    txn()

    (queue_name, tasks), _ = notifications.enqueue_tasks_async.call_args
    self.assertEqual(queue_name, 'backend-default')
    self.assertEqual(len(tasks), 2)
    t0 = tasks[0]
    self.assertEqual(t0.url, '/internal/task/buildbucket/pubsub')
    self.assertEqual(
        t0.headers['Pubsub-Topic'],
        'projects/testbed-test/topics/builds')
    self.assertEqual(json.loads(t0.headers['Pubsub-Attrs']), {
        'build_id': '1',
        'version': 'v1',
    })
    self.assertEqual(json.loads(t0.payload), {
        'build': api_common.build_to_dict(self.build),
        'hostname': 'buildbucket.example.com',
    })

    t1 = tasks[1]
    self.assertEqual(t1.url, '/internal/task/buildbucket/pubsub')
    self.assertEqual(
        t1.headers['Pubsub-Topic'],
        'projects/testbed-test/topics/builds')
    self.assertEqual(json.loads(t1.headers['Pubsub-Attrs']), {
        'build_id': '1',
        'version': 'v2',
    })
    notif = notification_pb2.Notification()
    notif.MergeFromString(t1.payload)
    self.assertEqual(notif.hostname, 'buildbucket.example.com')
    self.assertEqual(notif.build.id, self.build.key.id())
    self.assertEqual(
        notif.trigger,
        notification_pb2.NotificationTrigger(
            build_status_change=(
                notification_pb2.NotificationTrigger.BuildStatusChange(
                    new_status=common_pb2.SUCCESS)),
        ),
    )

  def test_callback_v1(self):
    self.build.pubsub_callback = model.PubSubCallback(
        topic='projects/example/topics/buildbucket',
        user_data='hello',
        auth_token='secret',
    )

    @ndb.transactional
    def txn():
      self.build.put()
      notifications.enqueue_notifications_async(self.build).get_result()

    txn()

    (queue_name, tasks), _ = notifications.enqueue_tasks_async.call_args
    self.assertEqual(queue_name, 'backend-default')
    self.assertEqual(len(tasks), 3)
    t = tasks[2]
    self.assertEqual(json.loads(t.headers['Pubsub-Attrs']), {
        'auth_token': 'secret',
        'build_id': '1',
        'version': 'v1',
    })
    self.assertEqual(json.loads(t.payload)['user_data'], 'hello')

  def test_callback_v2(self):
    self.build.pubsub_callback = model.PubSubCallback(
        topic='projects/example/topics/buildbucket',
        user_data='hello',
        auth_token='secret',
        v2=True,
    )

    @ndb.transactional
    def txn():
      assert isinstance(self.build.pubsub_callback.user_data, str)
      self.build.put()
      notifications.enqueue_notifications_async(self.build).get_result()

    txn()

    (queue_name, tasks), _ = notifications.enqueue_tasks_async.call_args
    self.assertEqual(queue_name, 'backend-default')
    self.assertEqual(len(tasks), 3)
    t = tasks[2]
    self.assertEqual(json.loads(t.headers['Pubsub-Attrs']), {
        'auth_token': 'secret',
        'build_id': '1',
        'version': 'v2',
    })
    notif = notification_pb2.Notification()
    notif.MergeFromString(t.payload)
    self.assertEqual(notif.hostname, 'buildbucket.example.com')
    self.assertEqual(notif.build.id, self.build.key.id())
    self.assertEqual(notif.user_data, 'hello')
