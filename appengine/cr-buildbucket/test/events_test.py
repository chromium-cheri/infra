# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime
import json

from google.appengine.ext import ndb

from testing_utils import testing
import mock

from test import test_util
import api
import events
import model


class NotificationsTest(testing.AppengineTestCase):
  @mock.patch('events.enqueue_task_async', autospec=True)
  @mock.patch(
      'google.appengine.api.app_identity.get_default_version_hostname',
      autospec=True)
  def test_enqueue_callback_task_if_needed(
      self, get_default_version_hostname, enqueue_task_async):
    get_default_version_hostname.return_value = 'buildbucket.example.com'
    self.patch(
        'components.utils.utcnow', return_value=datetime.datetime(2017, 1, 1))
    enqueue_task_async.return_value = test_util.future(None)

    build = model.Build(
        id=1,
        bucket='chromium',
        create_time=datetime.datetime(2017, 1, 1),
        pubsub_callback=model.PubSubCallback(
            topic='projects/example/topic/buildbucket',
            user_data='hello',
            auth_token='secret',
        ),
    )

    @ndb.transactional
    def txn():
      build.put()
      events.on_build_completing_async(build).get_result()
    txn()

    build = build.key.get()
    enqueue_task_async.assert_called_with(
        'backend-default',
        '/internal/task/buildbucket/notify/1',
        json.dumps({
          'topic': 'projects/example/topic/buildbucket',
          'message': {
            'build': api.build_to_dict(build),
            'hostname': 'buildbucket.example.com',
            'user_data': 'hello',
          },
          'attrs': {
            'build_id': '1',
            'auth_token': 'secret',
          },
        }, sort_keys=True),
        model.BUILD_TIMEOUT.total_seconds())
